package geo

import "testing"

func TestParseBBox(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    BBox
		wantErr bool
	}{
		{
			name: "valid montana box",
			in:   "-114.40,48.10,-114.20,48.30",
			want: BBox{MinLng: -114.40, MinLat: 48.10, MaxLng: -114.20, MaxLat: 48.30},
		},
		{name: "too few values", in: "-114.4,48.1,-114.2", wantErr: true},
		{name: "non-numeric", in: "a,b,c,d", wantErr: true},
		{name: "min not less than max", in: "-114.2,48.3,-114.4,48.1", wantErr: true},
		{name: "lat out of range", in: "-114.4,91,-114.2,92", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseBBox(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (result %+v)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestValidateLngLat(t *testing.T) {
	tests := []struct {
		name     string
		lng, lat float64
		wantErr  bool
	}{
		{"valid", -114.31, 48.20, false},
		{"lng too low", -181, 0, true},
		{"lat too high", 0, 91, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateLngLat(tt.lng, tt.lat)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateLngLat(%g,%g) err = %v, wantErr = %v", tt.lng, tt.lat, err, tt.wantErr)
			}
		})
	}
}
