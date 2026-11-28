package mybits

func OnesCount32(x uint32) int {
	var count int = 0
	for x > 0 {
		x = x & (x - 1)
		count++
	}
	return count
}

func Len32(x uint32) int {
	// largest := uint32(0)
	// largest = ^largest
	// largest = largest>>1
	// int(largest)
	if x == 0 {
		return 0
	}

	length := 32
	for i := 31; i > 0; i-- {
		if x>>i == 0 {
			length--
		} else {
			return length
		}
	}
	return length
}

func RotateLeft32(x uint32, k int) uint32 {
	var result uint32
	if k >= 0 {
		k = k % 32
		result = (x << k) | (x >> (32 - k))
	}
	if k < 0 {
		k = -k
		k = k % 32
		result = (x >> k) | (x << (32 - k))
	}
	return result
}

func Reverse32(x uint32) uint32 {
	r := uint32(0)
	for i := 0; i < 32; i++ {
		r = r << 1
		if (x >> i & 1) == 1 {
			r = r + 1
		}
	}
	return r
}

func ReverseBytes32(x uint32) uint32 {
	return (0xff000000&x)>>24 | (0x00ff0000&x)>>8 | (0x0000ff00&x)<<8 | (0x000000ff&x)<<24
}
