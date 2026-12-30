package config

import "testing"

func TestResolveProvider(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		explicit  string
		geminiKey string
		cohereKey string
		want      string
	}{
		{name: "explicit cohere", explicit: "cohere", geminiKey: "g", cohereKey: "c", want: ProviderCohere},
		{name: "explicit gemini", explicit: "GEMINI", geminiKey: "", cohereKey: "c", want: ProviderGemini},
		{name: "default gemini when both keys", geminiKey: "g", cohereKey: "c", want: ProviderGemini},
		{name: "cohere when only cohere key", cohereKey: "c", want: ProviderCohere},
		{name: "gemini fallback", want: ProviderGemini},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := resolveProvider(tt.explicit, tt.geminiKey, tt.cohereKey); got != tt.want {
				t.Fatalf("got %q want %q", got, tt.want)
			}
		})
	}
}
