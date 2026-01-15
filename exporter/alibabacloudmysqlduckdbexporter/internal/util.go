// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package internal // import "github.com/open-telemetry/opentelemetry-collector-contrib/exporter/alibabacloudmysqlduckdbexporter/internal"

import (
	"encoding/json"
	"go.opentelemetry.io/collector/pdata/pcommon"
	conventions "go.opentelemetry.io/otel/semconv/v1.38.0"
)

// GetServiceName extracts the service name from resource attributes.
func GetServiceName(resAttr pcommon.Map) string {
	if v, ok := resAttr.Get(string(conventions.ServiceNameKey)); ok {
		return v.AsString()
	}
	return ""
}

// AttributesToJSON converts pcommon.Map to JSON string for MySQL JSON column.
func AttributesToJSON(attributes pcommon.Map) (string, error) {
	if attributes.Len() == 0 {
		return "{}", nil
	}

	m := make(map[string]interface{})
	attributes.Range(func(k string, v pcommon.Value) bool {
		switch v.Type() {
		case pcommon.ValueTypeStr:
			m[k] = v.Str()
		case pcommon.ValueTypeInt:
			m[k] = v.Int()
		case pcommon.ValueTypeDouble:
			m[k] = v.Double()
		case pcommon.ValueTypeBool:
			m[k] = v.Bool()
		case pcommon.ValueTypeMap:
			// Recursively convert nested maps
			if nestedJSON, err := AttributesToJSON(v.Map()); err == nil {
				var nestedMap map[string]interface{}
				if json.Unmarshal([]byte(nestedJSON), &nestedMap) == nil {
					m[k] = nestedMap
				}
			}
		case pcommon.ValueTypeSlice:
			// Convert slice to array
			slice := v.Slice()
			arr := make([]interface{}, slice.Len())
			for i := 0; i < slice.Len(); i++ {
				item := slice.At(i)
				switch item.Type() {
				case pcommon.ValueTypeStr:
					arr[i] = item.Str()
				case pcommon.ValueTypeInt:
					arr[i] = item.Int()
				case pcommon.ValueTypeDouble:
					arr[i] = item.Double()
				case pcommon.ValueTypeBool:
					arr[i] = item.Bool()
				}
			}
			m[k] = arr
		}
		return true
	})

	jsonBytes, err := json.Marshal(m)
	if err != nil {
		return "{}", err
	}
	return string(jsonBytes), nil
}
