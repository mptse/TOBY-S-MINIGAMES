package main

import "testing"

func TestAssetBlobPath(t *testing.T) {
	tests := []struct {
		name   string
		value  string
		marker string
		want   string
		wantOK bool
	}{
		{
			name:   "public bundle URL",
			value:  "http://localhost:8080/uploads/games/trivia/v-123/index.html",
			marker: "games/trivia/",
			want:   "games/trivia/v-123/index.html",
			wantOK: true,
		},
		{
			name:   "unrelated thumbnail name",
			value:  "trivia-thumb.png",
			marker: "games/trivia/",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := assetBlobPath(test.value, test.marker)
			if got != test.want || ok != test.wantOK {
				t.Fatalf("assetBlobPath(%q, %q) = (%q, %t), want (%q, %t)", test.value, test.marker, got, ok, test.want, test.wantOK)
			}
		})
	}
}
