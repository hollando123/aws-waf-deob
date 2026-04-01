package main

var decodeTable [256]int8

func init() {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789+/="
	for i := range decodeTable {
		decodeTable[i] = -1
	}
	for i := 0; i < len(chars); i++ {
		decodeTable[chars[i]] = int8(i)
	}
}

type StringDecoder struct {
	table     []string
	decrement int
	cache     map[int]string
}

func NewDecoder(table []string, decrement int) *StringDecoder {
	return &StringDecoder{
		table:     table,
		decrement: decrement,
		cache:     make(map[int]string),
	}
}

func (d *StringDecoder) Get(index int) string {
	idx := index - d.decrement
	val := d.table[idx]

	return decodeObfuscated(val)
}

// chatGPT go brazyyy
func decodeObfuscated(input string) string {
	// --- base64-like decode ---
	out := make([]byte, 0, len(input)*3/4)

	var buffer int
	var bits int

	for i := 0; i < len(input); i++ {
		v := decodeTable[input[i]]
		if v < 0 {
			continue
		}

		buffer = (buffer << 6) | int(v)
		bits += 6

		if bits >= 8 {
			bits -= 8
			out = append(out, byte(buffer>>bits))
		}
	}

	// --- percent encode (fast manual) ---
	hex := "0123456789ABCDEF"
	encoded := make([]byte, 0, len(out)*3)

	for _, b := range out {
		encoded = append(encoded, '%', hex[b>>4], hex[b&0xF])
	}

	// --- decodeURIComponent ---
	return string(out)
}
