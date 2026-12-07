package escpos

import (
	"bytes"
	"testing"
)

func TestOpenDrawer(t *testing.T) {
	doc := New().OpenDrawer()
	got := doc.Bytes()
	want := []byte{0x1B, 0x70, 0x00, 25, 250}

	if !bytes.Equal(got, want) {
		t.Fatalf("OpenDrawer() = % X, want % X", got, want)
	}
}

func TestOpenDrawerWithPulse(t *testing.T) {
	tests := []struct {
		name    string
		pin     DrawerPin
		onTime  byte
		offTime byte
		want    []byte
	}{
		{
			name:    "pin 2 custom pulse",
			pin:     DrawerPin2,
			onTime:  50,
			offTime: 100,
			want:    []byte{0x1B, 0x70, 0x00, 50, 100},
		},
		{
			name:    "pin 5 custom pulse",
			pin:     DrawerPin5,
			onTime:  25,
			offTime: 250,
			want:    []byte{0x1B, 0x70, 0x01, 25, 250},
		},
		{
			name:    "invalid pin falls back to pin 2",
			pin:     DrawerPin(99),
			onTime:  25,
			offTime: 250,
			want:    []byte{0x1B, 0x70, 0x00, 25, 250},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New().OpenDrawerWithPulse(tt.pin, tt.onTime, tt.offTime)
			got := doc.Bytes()
			if !bytes.Equal(got, tt.want) {
				t.Fatalf("got % X, want % X", got, tt.want)
			}
		})
	}
}

func TestBeep(t *testing.T) {
	tests := []struct {
		name     string
		count    byte
		duration byte
		want     []byte
	}{
		{
			name:     "valid single short beep",
			count:    1,
			duration: 1,
			want:     []byte{0x1B, 0x42, 0x01, 0x01},
		},
		{
			name:     "valid maximum beep",
			count:    9,
			duration: 9,
			want:     []byte{0x1B, 0x42, 0x09, 0x09},
		},
		{
			name:     "count too low",
			count:    0,
			duration: 2,
			want:     nil,
		},
		{
			name:     "count too high",
			count:    10,
			duration: 2,
			want:     nil,
		},
		{
			name:     "duration too low",
			count:    2,
			duration: 0,
			want:     nil,
		},
		{
			name:     "duration too high",
			count:    2,
			duration: 10,
			want:     nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New().Beep(tt.count, tt.duration)

			if got := doc.Bytes(); !bytes.Equal(got, tt.want) {
				t.Errorf("Beep(%d, %d) = %v, want %v", tt.count, tt.duration, got, tt.want)
			}
		})
	}
}