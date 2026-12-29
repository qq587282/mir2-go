package protocol

import (
	"errors"
	"math"
	"time"
)

const sixBitBase byte = 0x3C

var errInvalidSixBit = errors.New("protocol: invalid 6-bit character")

// Encode6BitBuf mirrors Encode6BitBuf in Common/EncryptUnit.pas.
func Encode6BitBuf(src []byte) []byte {
	if len(src) == 0 {
		return nil
	}

	dst := make([]byte, 0, len(src)*4/3+1)

	var restCount int
	var rest byte

	for _, ch := range src {
		made := (rest | (ch >> (2 + restCount))) & 0x3F
		rest = ((ch << (8 - (2 + restCount))) >> 2) & 0x3F
		restCount += 2

		if restCount < 6 {
			dst = append(dst, made+sixBitBase)
			continue
		}

		dst = append(dst, made+sixBitBase, rest+sixBitBase)
		restCount = 0
		rest = 0
	}

	if restCount > 0 {
		dst = append(dst, rest+sixBitBase)
	}

	return dst
}

// EncodeBuffer encodes raw bytes with 6-bit encoding and returns them as a
// string, matching the Pascal EncodeBuffer helper.
func EncodeBuffer(src []byte) string {
	return string(Encode6BitBuf(src))
}

// EncodeString encodes a plain string with 6-bit encoding.
func EncodeString(src string) string {
	return EncodeBuffer([]byte(src))
}

// Decode6BitBuf mirrors Decode6BitBuf in Common/EncryptUnit.pas. Invalid
// characters reset the output buffer, exactly like the original implementation.
func Decode6BitBuf(src []byte) ([]byte, error) {
	masks := [...]byte{0, 0, 0xFC, 0xF8, 0xF0, 0xE0, 0xC0}

	dst := make([]byte, 0, len(src)*3/4+1)

	bitPos := 2
	madeBit := 0
	var tmp byte

	for _, raw := range src {
		if raw < sixBitBase {
			return nil, errInvalidSixBit
		}
		ch := raw - sixBitBase

		if madeBit+6 >= 8 {
			btByte := tmp | ((ch & 0x3F) >> (6 - bitPos))
			dst = append(dst, btByte)
			madeBit = 0
			if bitPos < 6 {
				bitPos += 2
			} else {
				bitPos = 2
				continue
			}
		}

		tmp = (ch << bitPos) & masks[bitPos]
		madeBit += 8 - bitPos
	}

	return dst, nil
}

// DecodeBuffer decodes a 6-bit encoded string into raw bytes.
func DecodeBuffer(src string) ([]byte, error) {
	return Decode6BitBuf([]byte(src))
}

const delphiEpochUnix = -2209161600

// DateTimeToDouble converts a time.Time into a Delphi TDateTime value.
func DateTimeToDouble(t time.Time) float64 {
	if t.IsZero() {
		return 0
	}
	unix := float64(t.Unix())
	frac := float64(t.Nanosecond()) / 1e9
	return (unix+frac)/86400.0 - float64(delphiEpochUnix)/86400.0
}

// DoubleToDateTime converts a Delphi TDateTime value into a time.Time.
func DoubleToDateTime(v float64) time.Time {
	if v <= 0 {
		return time.Time{}
	}
	sec := v*86400.0 + float64(delphiEpochUnix)
	whole := math.Floor(sec)
	return time.Unix(int64(whole), int64((sec-whole)*1e9))
}

// GetDayCount returns the whole day difference between two Delphi TDateTime
// values, matching the Pascal GetDayCount helper (never negative).
func GetDayCount(maxDate, minDate float64) int {
	diff := int(math.Trunc(maxDate) - math.Trunc(minDate))
	if diff < 0 {
		return 0
	}
	return diff
}
