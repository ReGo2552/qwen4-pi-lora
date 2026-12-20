package quiltbits

import ()

func (p *Panel) Touch(bit int, before func()) {
	if bit < 0 || bit >= 32 {
		return
	}
	v := p.word.Load()
	if before != nil {
		before()
	}
	p.word.Store(v | uint32(1)<<bit)
}
