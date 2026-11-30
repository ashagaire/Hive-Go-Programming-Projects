package mybits

import (
	"math/bits"
	"testing"
)

func TestOnesCount32(t *testing.T){
	tests := []struct {
		input uint32
		want int
	}{
		{0,0},
		{1,1},
		{2,1},
		{3,2},
		{7,3},
		{8,1},
		{15,4},
		{255,8},
		{1 << 31, 1},
		{0xAAAAAAAA, 16},
        {0x55555555, 16},
        {0xFFFFFFFF, 32},
	}
	for _, tt := range tests {
		got := OnesCount32(tt.input)
		if got != tt.want {
			t.Errorf("OnesCount32(%d) = %d; want %d",tt.input, got, tt.want)
		}
	}
	
}

func TestLen32(t *testing.T){
	tests := []struct{
		input uint32
		want int
	}{ {0,0},
		{1,1},
		{2,2},
		{5,3},
		{8,4},
		{15,4},
		{255,8},
	}
	for _, tt:= range tests{
		got := Len32(tt.input)
		if got != tt.want {
			t.Errorf("Len32(%d) = %d; want %d",tt.input, got, tt.want)
		}
	}
}

func TestRotateLeft32(t *testing.T) {
	tests := []struct{
		input uint32
		k int
	} {
		{145, 1},
		{290, 1},
		{939524241,4},
		{2147483647, 1},
		{4294967295, -15},
		{2863311530, 1},
	}
	for _, tt:= range tests{
		got := RotateLeft32(tt.input, tt.k)
		want := bits.RotateLeft32(tt.input, tt.k )
		if got != want {
			t.Errorf("RotateLeft32(%d) = %d; want %d",tt.input, got, want)
		}
	}
}

func TestReverse32(t *testing.T){
	tests:= []uint32{0x00000000,0x00000001,0x000000FF,0x00000012,0x12345678,0xAABBCCDD,0xFFFFFFFF,0x80000000}
	for _, tt:= range tests{
		got := Reverse32(tt)
		want := bits.Reverse32(tt )
		if got != want {
			t.Errorf("Reverse32(%d) = %d; want %d",tt, got, want)
		}
	}
}

func TestReverseBytes32(t *testing.T){
	tests:= []uint32{0x00000000,0x00000001,0x000000FF,0x00000012,0x12345678,0xAABBCCDD,0xFFFFFFFF,0x80000000}
	for _, tt:= range tests{
		got := ReverseBytes32(tt)
		want := bits.ReverseBytes32(tt )
		if got != want {
			t.Errorf("ReverseBytes32(%d) = %d; want %d",tt, got, want)
		}
	}
}