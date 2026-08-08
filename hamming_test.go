package main

import "testing"

func TestDistance(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"", "", 0},
		{"karolin", "kathrin", 3},
		{"1011101", "1001001", 2},
		{"中文a", "中文b", 1},
	}
	for _, c := range cases {
		got, err := Distance(c.a, c.b)
		if err != nil {
			t.Fatalf("Distance(%q,%q) 出错: %v", c.a, c.b, err)
		}
		if got != c.want {
			t.Errorf("Distance(%q,%q)=%d 想要 %d", c.a, c.b, got, c.want)
		}
	}
}

func TestDistanceBad(t *testing.T) {
	if _, err := Distance("ab", "abc"); err == nil {
		t.Error("长度不等该报错")
	}
}
