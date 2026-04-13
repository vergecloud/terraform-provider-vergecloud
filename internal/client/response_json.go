package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

// UnmarshalAPIResponse decodes VergeCloud JSON into result.
//
// Most CDN responses wrap the payload as {"data": <payload>, "message": "...", ...} or
// paginated lists as {"data": [...], "meta": {...}}. When the root is a JSON object and
// contains a "data" key, that value is unmarshaled into result. If "data" is absent but
// "body" is present (legacy), "body" is used. Otherwise the full JSON body is unmarshaled
// into result (non-object roots, or legacy responses without a wrapper).
func UnmarshalAPIResponse(body []byte, result any) error {
	if result == nil {
		return nil
	}

	b := bytes.TrimSpace(body)
	if len(b) == 0 {
		return nil
	}

	var obj map[string]json.RawMessage
	if err := json.Unmarshal(b, &obj); err != nil {
		return json.Unmarshal(b, result)
	}

	raw, ok := obj["data"]
	if !ok {
		raw, ok = obj["body"]
	}
	if !ok {
		return json.Unmarshal(b, result)
	}

	if err := json.Unmarshal(raw, result); err != nil {
		if err2 := json.Unmarshal(b, result); err2 != nil {
			return fmt.Errorf("%w (full body fallback: %v)", err, err2)
		}
	}

	return nil
}

func decodeJSONResponseBody(r io.Reader, result any) error {
	if result == nil {
		return nil
	}

	b, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}

	return UnmarshalAPIResponse(b, result)
}
