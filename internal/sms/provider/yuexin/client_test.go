package yuexin

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"aws-sam-gin/internal/sms/provider"
)

const testPassword = "0123456789abcdef0123456789abcdef"

func fixedClock(t time.Time) func() time.Time {
	return func() time.Time { return t }
}

func assertJSONKeys(t *testing.T, value map[string]json.RawMessage, expected ...string) {
	t.Helper()

	if len(value) != len(expected) {
		t.Fatalf("JSON keys: got %d, want %d: %v", len(value), len(expected), value)
	}
	for _, key := range expected {
		if _, ok := value[key]; !ok {
			t.Errorf("JSON key %q is missing", key)
		}
	}
}

func TestNewRejectsInvalidConfiguration(t *testing.T) {
	cases := []struct {
		name   string
		config Config
	}{
		{
			name:   "empty BaseURL",
			config: Config{BaseURL: "", Name: "test", Password: testPassword},
		},
		{
			name:   "non-HTTP scheme",
			config: Config{BaseURL: "ftp://example.com", Name: "test", Password: testPassword},
		},
		{
			name:   "no host",
			config: Config{BaseURL: "http://", Name: "test", Password: testPassword},
		},
		{
			name:   "empty Name",
			config: Config{BaseURL: "http://example.com", Name: "", Password: testPassword},
		},
		{
			name:   "invalid password (uppercase)",
			config: Config{BaseURL: "http://example.com", Name: "test", Password: "0123456789ABCDEF0123456789abcdef"},
		},
		{
			name:   "invalid password (short)",
			config: Config{BaseURL: "http://example.com", Name: "test", Password: "abc"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := New(tc.config, nil)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}

func TestSendBatchRejectsInvalidInputWithoutHTTP(t *testing.T) {
	c, err := New(Config{BaseURL: "http://example.com", Name: "test", Password: testPassword}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	cases := []struct {
		name string
		req  provider.BatchRequest
	}{
		{
			name: "empty SignID",
			req: provider.BatchRequest{
				SignID: "", TemplateID: "T1",
				Variables: map[string]string{"k": "v"},
				Phones:    []string{"13800138000"},
			},
		},
		{
			name: "empty TemplateID",
			req: provider.BatchRequest{
				SignID: "S1", TemplateID: "",
				Variables: map[string]string{"k": "v"},
				Phones:    []string{"13800138000"},
			},
		},
		{
			name: "empty Variables",
			req: provider.BatchRequest{
				SignID: "S1", TemplateID: "T1",
				Variables: map[string]string{},
				Phones:    []string{"13800138000"},
			},
		},
		{
			name: "empty Phones",
			req: provider.BatchRequest{
				SignID: "S1", TemplateID: "T1",
				Variables: map[string]string{"k": "v"},
				Phones:    []string{},
			},
		},
		{
			name: "blank phone entry",
			req: provider.BatchRequest{
				SignID: "S1", TemplateID: "T1",
				Variables: map[string]string{"k": "v"},
				Phones:    []string{"13800138000", "   "},
			},
		},
		{
			name: "too many phones",
			req: provider.BatchRequest{
				SignID: "S1", TemplateID: "T1",
				Variables: map[string]string{"k": "v"},
				Phones:    make([]string, 101),
			},
		},
		{
			name: "extend too long",
			req: provider.BatchRequest{
				SignID: "S1", TemplateID: "T1",
				Variables: map[string]string{"k": "v"},
				Phones:    []string{"13800138000"},
				Extend:    strings.Repeat("x", 65),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := c.SendBatch(context.Background(), tc.req)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if _, ok := err.(provider.ValidationError); !ok {
				t.Fatalf("expected ValidationError, got %T: %v", err, err)
			}
		})
	}
}

func TestSendBatchAllows64RuneExtendAndRejects65Runes(t *testing.T) {
	fixedTime, _ := time.ParseInLocation("20060102150405", "20170101080000", time.Local)

	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response{
			Code:      "00",
			Message:   "提交成功",
			RequestID: "16011514475100000001",
		})
	}))
	defer srv.Close()

	c, err := New(Config{BaseURL: srv.URL, Name: "testuser", Password: testPassword}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	c.now = fixedClock(fixedTime)

	okExtend := strings.Repeat("测", 64)
	if got := utf8.RuneCountInString(okExtend); got != 64 {
		t.Fatalf("test setup: got %d runes, want 64", got)
	}
	sub, err := c.SendBatch(context.Background(), provider.BatchRequest{
		SignID:     "SIGN1",
		TemplateID: "TMPL1",
		Variables:  map[string]string{"code": "1234"},
		Phones:     []string{"13800138000"},
		Extend:     okExtend,
	})
	if err != nil {
		t.Fatalf("SendBatch 64-rune extend: %v", err)
	}
	if sub.RequestID != "16011514475100000001" {
		t.Fatalf("RequestID: got %s, want 16011514475100000001", sub.RequestID)
	}

	var payload batchRequest
	if err := json.Unmarshal(gotBody, &payload); err != nil {
		t.Fatalf("unmarshal body: %v", err)
	}
	if payload.Extend != okExtend {
		t.Fatalf("Extend: got %q, want %q", payload.Extend, okExtend)
	}

	badExtend := strings.Repeat("测", 65)
	if got := utf8.RuneCountInString(badExtend); got != 65 {
		t.Fatalf("test setup: got %d runes, want 65", got)
	}
	_, err = c.SendBatch(context.Background(), provider.BatchRequest{
		SignID:     "SIGN1",
		TemplateID: "TMPL1",
		Variables:  map[string]string{"code": "1234"},
		Phones:     []string{"13800138000"},
		Extend:     badExtend,
	})
	if err == nil {
		t.Fatal("expected error for 65-rune extend, got nil")
	}
	if _, ok := err.(provider.ValidationError); !ok {
		t.Fatalf("expected ValidationError, got %T: %v", err, err)
	}
}

func TestSendBatchBuildsSignedVendorRequest(t *testing.T) {
	fixedTime, _ := time.ParseInLocation("20060102150405", "20170101080000", time.Local)
	expectedPwd := md5Hex(testPassword + "20170101080000")

	var gotReq *http.Request
	var gotBody []byte

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotReq = r
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response{
			Code:      "00",
			Message:   "提交成功",
			RequestID: "16011514475100000001",
		})
	}))
	defer srv.Close()

	c, err := New(Config{BaseURL: srv.URL, Name: "testuser", Password: testPassword}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	c.now = fixedClock(fixedTime)

	req := provider.BatchRequest{
		SignID:     "SIGN1",
		TemplateID: "TMPL1",
		Variables:  map[string]string{"code": "1234"},
		Phones:     []string{"13800138000", "13900139000"},
		SubID:      "01",
		Extend:     "batch-trace",
	}

	sub, err := c.SendBatch(context.Background(), req)
	if err != nil {
		t.Fatalf("SendBatch: %v", err)
	}

	if gotReq.Method != http.MethodPost {
		t.Errorf("method: got %s, want POST", gotReq.Method)
	}
	if gotReq.URL.Path != "/HttpSmsTmptMt" {
		t.Errorf("path: got %s, want /HttpSmsTmptMt", gotReq.URL.Path)
	}
	if ct := gotReq.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type: got %s, want application/json", ct)
	}

	var rawPayload map[string]json.RawMessage
	if err := json.Unmarshal(gotBody, &rawPayload); err != nil {
		t.Fatalf("unmarshal raw body: %v", err)
	}
	assertJSONKeys(t, rawPayload,
		"Name", "Pwd", "Mttime", "SignId", "TemplateId",
		"Variables", "Phones", "SubId", "Extend",
	)

	var payload batchRequest
	if err := json.Unmarshal(gotBody, &payload); err != nil {
		t.Fatalf("unmarshal body: %v", err)
	}
	if payload.Password != expectedPwd {
		t.Errorf("Pwd: got %s, want %s", payload.Password, expectedPwd)
	}
	if payload.SubmitTime != "20170101080000" {
		t.Errorf("Mttime: got %s, want 20170101080000", payload.SubmitTime)
	}
	if payload.Phones != "13800138000,13900139000" {
		t.Errorf("Phones: got %s, want 13800138000,13900139000", payload.Phones)
	}
	if payload.Name != "testuser" {
		t.Errorf("Name: got %s, want testuser", payload.Name)
	}

	if sub.RequestID != "16011514475100000001" {
		t.Errorf("RequestID: got %s, want 16011514475100000001", sub.RequestID)
	}
	if sub.Code != "00" || sub.Message != "提交成功" {
		t.Errorf("provider result: got code=%q message=%q", sub.Code, sub.Message)
	}
}

func TestSendPointToPointBuildsVendorRequest(t *testing.T) {
	fixedTime, _ := time.ParseInLocation("20060102150405", "20170101080000", time.Local)
	expectedPwd := md5Hex(testPassword + "20170101080000")

	var gotReq *http.Request
	var gotBody []byte

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotReq = r
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response{
			Code:      "00",
			Message:   "提交成功",
			RequestID: "p2p-req-001",
		})
	}))
	defer srv.Close()

	c, err := New(Config{BaseURL: srv.URL, Name: "testuser", Password: testPassword}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	c.now = fixedClock(fixedTime)

	req := provider.PointToPointRequest{
		SignID:     "SIGN1",
		TemplateID: "TMPL1",
		Messages: []provider.PointToPointMessage{
			{Variables: map[string]string{"code": "1111"}, Phones: []string{"13800138001", "13800138003"}},
			{Variables: map[string]string{"code": "2222"}, Phones: []string{"13800138002"}},
		},
		SubID:  "02",
		Extend: "p2p-trace",
	}

	sub, err := c.SendPointToPoint(context.Background(), req)
	if err != nil {
		t.Fatalf("SendPointToPoint: %v", err)
	}

	if gotReq.URL.Path != "/HttpSmsTmptP2PMt" {
		t.Errorf("path: got %s, want /HttpSmsTmptP2PMt", gotReq.URL.Path)
	}

	var rawPayload map[string]json.RawMessage
	if err := json.Unmarshal(gotBody, &rawPayload); err != nil {
		t.Fatalf("unmarshal raw body: %v", err)
	}
	assertJSONKeys(t, rawPayload,
		"Name", "Pwd", "Mttime", "SignId", "TemplateId",
		"Msgs", "SubId", "Extend",
	)
	var rawMessages []map[string]json.RawMessage
	if err := json.Unmarshal(rawPayload["Msgs"], &rawMessages); err != nil {
		t.Fatalf("unmarshal raw Msgs: %v", err)
	}
	for _, message := range rawMessages {
		assertJSONKeys(t, message, "Variables", "Phones")
	}

	var payload pointToPointRequest
	if err := json.Unmarshal(gotBody, &payload); err != nil {
		t.Fatalf("unmarshal body: %v", err)
	}
	if payload.Password != expectedPwd {
		t.Errorf("Pwd: got %s, want %s", payload.Password, expectedPwd)
	}
	if len(payload.Messages) != 2 {
		t.Fatalf("Msgs: got %d, want 2", len(payload.Messages))
	}
	if payload.Messages[0].Phones != "13800138001,13800138003" {
		t.Errorf("Msgs[0].Phones: got %s, want 13800138001,13800138003", payload.Messages[0].Phones)
	}
	if payload.Messages[1].Phones != "13800138002" {
		t.Errorf("Msgs[1].Phones: got %s, want 13800138002", payload.Messages[1].Phones)
	}
	if payload.Messages[0].Variables["code"] != "1111" {
		t.Errorf("Msgs[0].Variables[code]: got %s, want 1111", payload.Messages[0].Variables["code"])
	}
	if payload.Messages[1].Variables["code"] != "2222" {
		t.Errorf("Msgs[1].Variables[code]: got %s, want 2222", payload.Messages[1].Variables["code"])
	}
	if sub.RequestID != "p2p-req-001" {
		t.Errorf("RequestID: got %s, want p2p-req-001", sub.RequestID)
	}
	if sub.Code != "00" || sub.Message != "提交成功" {
		t.Errorf("provider result: got code=%q message=%q", sub.Code, sub.Message)
	}
}

func TestSendPreservesBaseURLPathPrefix(t *testing.T) {
	var gotPaths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPaths = append(gotPaths, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response{Code: "00", RequestID: "request-id"})
	}))
	defer srv.Close()

	c, err := New(Config{
		BaseURL:  srv.URL + "/gateway/yuexin/",
		Name:     "testuser",
		Password: testPassword,
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	_, err = c.SendBatch(context.Background(), provider.BatchRequest{
		SignID:     "SIGN1",
		TemplateID: "TMPL1",
		Variables:  map[string]string{"code": "1234"},
		Phones:     []string{"13800138000"},
	})
	if err != nil {
		t.Fatalf("SendBatch: %v", err)
	}
	_, err = c.SendPointToPoint(context.Background(), provider.PointToPointRequest{
		SignID:     "SIGN1",
		TemplateID: "TMPL1",
		Messages: []provider.PointToPointMessage{{
			Variables: map[string]string{"code": "1234"},
			Phones:    []string{"13800138000"},
		}},
	})
	if err != nil {
		t.Fatalf("SendPointToPoint: %v", err)
	}

	wantPaths := []string{
		"/gateway/yuexin/HttpSmsTmptMt",
		"/gateway/yuexin/HttpSmsTmptP2PMt",
	}
	if len(gotPaths) != len(wantPaths) {
		t.Fatalf("request count: got %d, want %d", len(gotPaths), len(wantPaths))
	}
	for i, want := range wantPaths {
		if gotPaths[i] != want {
			t.Errorf("request %d path: got %s, want %s", i, gotPaths[i], want)
		}
	}
}

func TestSendPointToPointRejectsInvalidMessage(t *testing.T) {
	c, err := New(Config{BaseURL: "http://example.com", Name: "test", Password: testPassword}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	cases := []struct {
		name string
		req  provider.PointToPointRequest
	}{
		{
			name: "empty SignID",
			req: provider.PointToPointRequest{
				SignID:     "",
				TemplateID: "T1",
				Messages:   []provider.PointToPointMessage{{Variables: map[string]string{"k": "v"}, Phones: []string{"13800138000"}}},
			},
		},
		{
			name: "empty TemplateID",
			req: provider.PointToPointRequest{
				SignID:     "S1",
				TemplateID: "",
				Messages:   []provider.PointToPointMessage{{Variables: map[string]string{"k": "v"}, Phones: []string{"13800138000"}}},
			},
		},
		{
			name: "no messages",
			req: provider.PointToPointRequest{
				SignID:     "S1",
				TemplateID: "T1",
				Messages:   []provider.PointToPointMessage{},
			},
		},
		{
			name: "blank phone in message",
			req: provider.PointToPointRequest{
				SignID:     "S1",
				TemplateID: "T1",
				Messages:   []provider.PointToPointMessage{{Variables: map[string]string{"k": "v"}, Phones: []string{"  "}}},
			},
		},
		{
			name: "too many phones in message",
			req: provider.PointToPointRequest{
				SignID:     "S1",
				TemplateID: "T1",
				Messages:   []provider.PointToPointMessage{{Variables: map[string]string{"k": "v"}, Phones: make([]string, 101)}},
			},
		},
		{
			name: "extend too long",
			req: provider.PointToPointRequest{
				SignID:     "S1",
				TemplateID: "T1",
				Messages:   []provider.PointToPointMessage{{Variables: map[string]string{"k": "v"}, Phones: []string{"13800138000"}}},
				Extend:     strings.Repeat("测", 65),
			},
		},
		{
			name: "empty Variables in message",
			req: provider.PointToPointRequest{
				SignID:     "S1",
				TemplateID: "T1",
				Messages:   []provider.PointToPointMessage{{Variables: map[string]string{}, Phones: []string{"13800138000"}}},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := c.SendPointToPoint(context.Background(), tc.req)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if _, ok := err.(provider.ValidationError); !ok {
				t.Fatalf("expected ValidationError, got %T: %v", err, err)
			}
			if tc.name == "empty Variables in message" {
				ve := err.(provider.ValidationError)
				if ve.Field != "Messages[0].Variables" {
					t.Fatalf("Field: got %s, want Messages[0].Variables", ve.Field)
				}
			}
		})
	}
}

func TestSendReturnsHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c, err := New(Config{BaseURL: srv.URL, Name: "test", Password: testPassword}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	_, err = c.SendBatch(context.Background(), provider.BatchRequest{
		SignID:     "S1",
		TemplateID: "T1",
		Variables:  map[string]string{"k": "v"},
		Phones:     []string{"13800138000"},
	})
	var httpErr provider.HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("expected HTTPError, got %T: %v", err, err)
	}
	if httpErr.StatusCode != http.StatusInternalServerError {
		t.Errorf("StatusCode: got %d, want %d", httpErr.StatusCode, http.StatusInternalServerError)
	}
}

func TestSendReturnsDecodeError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		io.WriteString(w, "not-json{{{")
	}))
	defer srv.Close()

	c, err := New(Config{BaseURL: srv.URL, Name: "test", Password: testPassword}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	_, err = c.SendBatch(context.Background(), provider.BatchRequest{
		SignID:     "S1",
		TemplateID: "T1",
		Variables:  map[string]string{"k": "v"},
		Phones:     []string{"13800138000"},
	})
	var decErr provider.DecodeError
	if !errors.As(err, &decErr) {
		t.Fatalf("expected DecodeError, got %T: %v", err, err)
	}
}

func TestSendReturnsVendorError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response{
			Code:      "10",
			Message:   "invalid sign",
			RequestID: "vendor-req-99",
		})
	}))
	defer srv.Close()

	c, err := New(Config{BaseURL: srv.URL, Name: "test", Password: testPassword}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	_, err = c.SendBatch(context.Background(), provider.BatchRequest{
		SignID:     "S1",
		TemplateID: "T1",
		Variables:  map[string]string{"k": "v"},
		Phones:     []string{"13800138000"},
	})
	var vendErr provider.VendorError
	if !errors.As(err, &vendErr) {
		t.Fatalf("expected VendorError, got %T: %v", err, err)
	}
	if vendErr.Code != "10" {
		t.Errorf("Code: got %s, want 10", vendErr.Code)
	}
	if vendErr.Message != "invalid sign" {
		t.Errorf("Message: got %s, want 'invalid sign'", vendErr.Message)
	}
	if vendErr.RequestID != "vendor-req-99" {
		t.Errorf("RequestID: got %s, want vendor-req-99", vendErr.RequestID)
	}
}

func TestSendHonorsContextCancellation(t *testing.T) {
	started := make(chan struct{})
	unblock := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
		case <-unblock:
		}
	}))
	defer func() {
		close(unblock)
		srv.Close()
	}()

	c, err := New(Config{BaseURL: srv.URL, Name: "test", Password: testPassword}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-started
		cancel()
	}()

	_, err = c.SendBatch(ctx, provider.BatchRequest{
		SignID:     "S1",
		TemplateID: "T1",
		Variables:  map[string]string{"k": "v"},
		Phones:     []string{"13800138000"},
	})
	if err == nil {
		t.Fatal("expected error from cancelled context, got nil")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected errors.Is(err, context.Canceled), got %v", err)
	}
}
