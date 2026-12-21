package drda

import (
	"testing"

	"github.com/gizmodata/adbc-driver-db2/internal/ddm"
	"github.com/stretchr/testify/require"
)

// Issue #14: Db2 for i describes a column whose CCSID differs from the
// connection's TYPDEF (here 28709, the single-byte part of 937) with an
// MDD + SDA override. The SDA's first byte is an FD:OCA representation
// (0x11, two-byte-length character), not a DRDA type; the DRDA type is
// the MDD's (0x32, VARCHAR). Reading 0x11 as a DRDA type (nullable zoned
// decimal) put the row decoder out of sync.
//
// The QRYDSC and QRYDTA are the bytes Db2 for i V7R5 sent for
// SELECT TABLE_SCHEMA, TABLE_NAME FROM QSYS2.SYSTABLES FETCH FIRST 5 ROWS ONLY
// (row data redacted to X by the reporter).
var db2iSystablesQRYDSC = []byte{
	0x07, 0x78, 0x00, 0x05, 0x01, 0x01, 0x32, // MDD: SDA for DRDA type 0x32 (VARCHAR)
	0x0C, 0x70, 0x80, 0x11, 0x00, 0x00, 0x70, 0x25, 0x01, 0x01, 0x7F, 0xFF, // SDA LID 0x80: FD:OCA 0x11, CCSID 28709
	0x07, 0x78, 0x00, 0x05, 0x02, 0x01, 0xD0, // MDD: GDA
	0x09, 0x76, 0xD0, 0x80, 0x00, 0x80, 0x80, 0x00, 0x80, // GDA: two columns of LID 0x80, length 128
	0x07, 0x78, 0x00, 0x05, 0x03, 0x01, 0xE0, // MDD: RLO
	0x09, 0x71, 0xE0, 0x54, 0x00, 0x01, 0xD0, 0x00, 0x01, // RLO SQLCADTA
	0x07, 0x78, 0x00, 0x05, 0x04, 0x01, 0xF0, // MDD: RLO
	0x06, 0x71, 0xF0, 0xE0, 0x00, 0x00, // RLO SQLDTARD
}

func TestParseQRYDSCSDAOverride(t *testing.T) {
	fields, err := ParseQRYDSC(db2iSystablesQRYDSC)
	require.NoError(t, err)
	require.Equal(t, []FieldDesc{
		{Type: TypeVarChar, Length: 128, CCSID: 28709},
		{Type: TypeVarChar, Length: 128, CCSID: 28709},
	}, fields)
}

func TestParseQRYDSCSDAWithoutMDD(t *testing.T) {
	_, err := ParseQRYDSC(db2iSystablesQRYDSC[7:])
	require.ErrorContains(t, err, "SDA triplet (LID 0x80) without a preceding MDD")
}

func TestDecodeDb2iSDAOverrideRows(t *testing.T) {
	fields, err := ParseQRYDSC(db2iSystablesQRYDSC)
	require.NoError(t, err)

	row := func(schema, table string) []byte {
		b := []byte{0xFF, 0x00} // null SQLCA, row present; both columns NOT NULL
		for _, s := range []string{schema, table} {
			e := ddm.EncodeEBCDIC(s)
			b = append(b, byte(len(e)>>8), byte(len(e)))
			b = append(b, e...)
		}
		return b
	}
	x := func(n int) string {
		b := make([]byte, n)
		for i := range b {
			b[i] = 'X'
		}
		return string(b)
	}

	// The trace's own 96-byte block: (4,10) (5,9) (4,8) (4,8) (4,10).
	var traced []byte
	var want [][]Value
	for _, n := range [][2]int{{4, 10}, {5, 9}, {4, 8}, {4, 8}, {4, 10}} {
		traced = append(traced, row(x(n[0]), x(n[1]))...)
		want = append(want, []Value{x(n[0]), x(n[1])})
	}
	require.Len(t, traced, 96)

	// Real names, plus '[' and '!', which differ between code pages 37
	// and 500 (the fallback for unknown EBCDIC pages).
	ebcdic37 := []byte{0xBA, 0x5A} // "[!" in code page 37
	named := append(row("QSYS2", "SYSTABLES"), 0xFF, 0x00, 0x00, 0x04, 0xD8, 0xC7, 0xD7, 0xD3, 0x00, 0x02)
	named = append(named, ebcdic37...)

	for _, le := range []bool{false, true} {
		dec := RowDecoder{Fields: fields, LittleEndian: le, CCSIDSBC: 37, CCSIDDBC: 835, CCSIDMBC: 937}

		var rows [][]Value
		left, ca, err := dec.DecodeBlock(traced, func(r []Value) error { rows = append(rows, r); return nil }, nil)
		require.NoError(t, err)
		require.Nil(t, ca)
		require.Empty(t, left)
		require.Equal(t, want, rows)

		rows = nil
		left, ca, err = dec.DecodeBlock(named, func(r []Value) error { rows = append(rows, r); return nil }, nil)
		require.NoError(t, err)
		require.Nil(t, ca)
		require.Empty(t, left)
		require.Equal(t, [][]Value{{"QSYS2", "SYSTABLES"}, {"QGPL", "[!"}}, rows)
	}
}

// A nullable override: the MDD names 0x33 (nullable VARCHAR), so each
// value carries a null indicator.
func TestDecodeSDAOverrideNullable(t *testing.T) {
	dsc := append([]byte(nil), db2iSystablesQRYDSC...)
	dsc[6] = TypeNVarChar
	fields, err := ParseQRYDSC(dsc)
	require.NoError(t, err)
	require.True(t, fields[0].Nullable())

	block := []byte{0xFF, 0x00, 0xFF, 0x00, 0x00, 0x01, 0xC1} // NULL, "A"
	dec := RowDecoder{Fields: fields, CCSIDSBC: 37}
	var rows [][]Value
	left, ca, err := dec.DecodeBlock(block, func(r []Value) error { rows = append(rows, r); return nil }, nil)
	require.NoError(t, err)
	require.Nil(t, ca)
	require.Empty(t, left)
	require.Equal(t, [][]Value{{nil, "A"}}, rows)
}
