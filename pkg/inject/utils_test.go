package inject

import (
	"encoding/json"
	"fmt"
	"github.com/stretchr/testify/assert"
	corev1 "k8s.io/api/core/v1"
	"testing"
)

func Test_containsEnvoyContainer(t *testing.T) {
	type args struct {
		pod *corev1.Pod
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			name: "contains envoy container",
			args: args{
				pod: &corev1.Pod{
					Spec: corev1.PodSpec{
						Containers: []corev1.Container{
							{
								Name: "envoy",
							},
						},
					},
				},
			},
			want: true,
		},
		{
			name: "doesn't contains envoy container",
			args: args{
				pod: &corev1.Pod{
					Spec: corev1.PodSpec{
						Containers: []corev1.Container{
							{
								Name: "other",
							},
						},
					},
				},
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := containsEnvoyContainer(tt.args.pod)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_jsonString(t *testing.T) {
	tests := []struct {
		name  string
		value interface{}
		want  string
	}{
		{name: "empty string", value: "", want: `""`},
		{name: "plain string", value: "80,443", want: `"80,443"`},
		{name: "double quotes", value: `a"b`, want: `"a\"b"`},
		{name: "backslash", value: `a\b`, want: `"a\\b"`},
		{name: "control characters", value: "a\n\t\x00b", want: `"a\n\t\u0000b"`},
		{name: "html characters", value: "<&>", want: `"\u003c\u0026\u003e"`},
		{name: "int", value: 1, want: `"1"`},
		{name: "int64", value: int64(15001), want: `"15001"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := jsonString(tt.value)
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)

			var decoded string
			assert.NoError(t, json.Unmarshal([]byte(got), &decoded))
			assert.Equal(t, fmt.Sprint(tt.value), decoded)
		})
	}
}
