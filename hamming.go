package main

import "errors"

var ErrLength = errors.New("hamming: 两个串长度不一致")

// Distance 计算汉明距离：等长串之间对应位置不同的字符数。
// 长度不等直接报错。
func Distance(a, b string) (int, error) {
	ra := []rune(a)
	rb := []rune(b)
	if len(ra) != len(rb) {
		return 0, ErrLength
	}
	d := 0
	for i := range ra {
		if ra[i] != rb[i] {
			d++
		}
	}
	return d, nil
}
