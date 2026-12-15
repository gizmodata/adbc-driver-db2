package drda

import (
	"testing"

	"github.com/gizmodata/adbc-driver-db2/internal/ddm"
	"github.com/stretchr/testify/require"
)

// Issue #12: numeric parameters follow the TYPDEF the client declared in
// ACCRDB (QTDSQLX86, little-endian), whatever the server's own order.
func TestParamByteOrderFollowsClientTypdef(t *testing.T) {
	require.Equal(t, "QTDSQLX86", clientTypdef, "update the parameter byte order with the declared TYPDEF")
	for _, serverLE := range []bool{true, false} {
		c := &Conn{Server: ServerInfo{LittleEndian: serverLE}}
		cases := []struct {
			typ  byte
			v    Value
			want []byte
		}{
			{typ: TypeNSmall, v: int64(7), want: []byte{0x07, 0x00}},
			{typ: TypeNInteger, v: int64(7), want: []byte{0x07, 0x00, 0x00, 0x00}},
			{typ: TypeNInteger8, v: int64(7), want: []byte{0x07, 0, 0, 0, 0, 0, 0, 0}},
			{typ: TypeNFloat8, v: 1.0, want: []byte{0, 0, 0, 0, 0, 0, 0xF0, 0x3F}},
		}
		for _, tc := range cases {
			got, err := c.appendParam(nil, paramEncoding{drdaType: tc.typ}, ColumnDesc{}, tc.v)
			require.NoError(t, err)
			require.Equal(t, tc.want, got, "type 0x%02X serverLE=%v", tc.typ, serverLE)
		}
	}
}

// Issue #13: Db2 for i sends DATE/TIME/TIMESTAMP as EBCDIC text.
func TestDecodeDatetimeEBCDIC(t *testing.T) {
	block := func(fields []FieldDesc, texts ...string) []byte {
		b := []byte{0xFF, 0x00} // null SQLCA, row present
		for i, s := range texts {
			if fields[i].Nullable() {
				b = append(b, 0x00)
			}
			b = append(b, ddm.EncodeEBCDIC(s)...)
		}
		return b
	}
	fields := []FieldDesc{
		{Type: TypeDate | 1, Length: 10},
		{Type: TypeTime | 1, Length: 8},
		{Type: TypeTimestamp, Length: 26},
	}
	for _, le := range []bool{false, true} {
		dec := RowDecoder{Fields: fields, LittleEndian: le, CCSIDSBC: 37}
		var rows [][]Value
		left, ca, err := dec.DecodeBlock(block(fields, "2026-12-14", "17.34.44", "2026-12-14-17.34.44.123456"),
			func(r []Value) error { rows = append(rows, r); return nil }, nil)
		require.NoError(t, err)
		require.Nil(t, ca)
		require.Empty(t, left)
		require.Len(t, rows, 1)
		require.Equal(t, Date{Year: 2026, Month: 12, Day: 14}, rows[0][0])
		require.Equal(t, Time{Hour: 17, Minute: 34, Second: 44}, rows[0][1])
		require.Equal(t, Timestamp{Date: Date{Year: 2026, Month: 12, Day: 14}, Time: Time{Hour: 17, Minute: 34, Second: 44}, Nanos: 123456000}, rows[0][2])
	}
}

func TestParseDatetimeFormats(t *testing.T) {
	want := Date{Year: 2026, Month: 12, Day: 14}
	for _, s := range []string{"2026-12-14", "12/14/2026", "14.12.2026"} {
		require.Equal(t, want, parseDate(s), s)
	}
	for s, w := range map[string]Time{
		"17:34:44": {Hour: 17, Minute: 34, Second: 44},
		"17.34.44": {Hour: 17, Minute: 34, Second: 44},
		"05:34 PM": {Hour: 17, Minute: 34},
		"12:05 AM": {Hour: 0, Minute: 5},
		"12:05 PM": {Hour: 12, Minute: 5},
	} {
		require.Equal(t, w, parseTime(s), s)
	}
}

// A datetime the decoder cannot read is an error naming the type, never a
// string handed to the Arrow builder, and the value stays out of it.
func TestDecodeDatetimeUnrecognized(t *testing.T) {
	fields := []FieldDesc{{Type: TypeDate, Length: 8}}
	dec := RowDecoder{Fields: fields}
	_, _, err := dec.DecodeBlock(append([]byte{0xFF, 0x00}, "26/12/14"...), func([]Value) error { return nil }, nil)
	require.ErrorContains(t, err, "DATE value in an unrecognized format (8 bytes)")
	require.NotContains(t, err.Error(), "26/12/14")
}
