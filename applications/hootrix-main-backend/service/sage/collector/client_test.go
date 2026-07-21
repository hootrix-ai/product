package collector

import (
	"encoding/json"
	"testing"
)

func TestUnmarshalCollectorBody_envelope(t *testing.T) {
	body := []byte(`{"code":200,"message":"","request_id":"x","result":{"traces":[{"trace_id":"t1","total_tokens":42}],"spans":[]}}`)
	var out FeatureBundle
	if err := unmarshalCollectorBody(body, &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Traces) != 1 || out.Traces[0].TraceID != "t1" || out.Traces[0].TotalTokens != 42 {
		t.Fatalf("got %+v", out)
	}
}

func TestUnmarshalCollectorBody_rawJSON(t *testing.T) {
	body := []byte(`{"rows":[{"trace_id":"t2","total_tokens":7}]}`)
	var out TopTracesResponse
	if err := unmarshalCollectorBody(body, &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Rows) != 1 || out.Rows[0].TotalTokens != 7 {
		t.Fatalf("got %+v", out)
	}
}

func TestUnmarshalCollectorBody_errorCode(t *testing.T) {
	body := []byte(`{"code":500,"message":"db down","result":{}}`)
	var out FeatureBundle
	err := unmarshalCollectorBody(body, &out)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestUnmarshalCollectorBody_roundTrip(t *testing.T) {
	fb := FeatureBundle{}
	fb.Scope.TraceID = "abc"
	fb.Traces = []TraceRow{{TraceID: "abc", TotalTokens: 100}}
	raw, _ := json.Marshal(map[string]any{"code": 200, "result": fb})
	var out FeatureBundle
	if err := unmarshalCollectorBody(raw, &out); err != nil {
		t.Fatal(err)
	}
	if out.Scope.TraceID != "abc" || out.Traces[0].TotalTokens != 100 {
		t.Fatalf("got %+v", out)
	}
}
