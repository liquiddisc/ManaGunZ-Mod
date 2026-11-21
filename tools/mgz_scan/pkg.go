// The pkg way : ManaGunZ_pc_scan.pkg, installed on the PS3 (Package Manager), puts the drives' scan lists in
// ManaGunZ's folder (USRDIR/setting/pc_scan). From mgz_covers_pkg's pkg writer.
package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"os"
)

const contentID = "EP0001-MANAGUNZ0_00-0000000000000000"

var paramSFO, _ = base64.StdEncoding.DecodeString(
	"AFBTRgEBAADkAAAAbAEAAA0AAAAAAAQCBgAAAAgAAAAAAAAACAAEBAQAAAAEAAAACAAAABIABAQEAAAABAAAAAwAAAAbAAQCAwAA" +
		"AAQAAAAQAAAAJAAEBAQAAAAEAAAAFAAAADIABAITAQAAAAIAABgAAAA6AAQEBAAAAAQAAAAYAgAASQAEAggAAAAIAAAAHAIAAFgA" +
		"BAQEAAAABAAAACQCAABjAAQEBAAAAAQAAAAoAgAAcAAEAg8AAACAAAAALAIAAHYABAIKAAAAEAAAAKwCAAB/AAQCBgAAAAgAAAC8" +
		"AgAAQVBQX1ZFUgBBVFRSSUJVVEUAQk9PVEFCTEUAQ0FURUdPUlkASVRFTV9QUklPUklUWQBMSUNFTlNFAFBBUkVOVEFMX0xFVkVM" +
		"AFBTM19TWVNURU1fVkVSAFJFU09MVVRJT04AU09VTkRfRk9STUFUAFRJVExFAFRJVExFX0lEAFZFUlNJT04AADAxLjAwAAAAhQAA" +
		"AAEAAABIRwAAAAAAAFRoaXMgYXBwbGljYXRpb24gd2FzIGNyZWF0ZWQgd2l0aCB0aGUgb2ZmaWNpYWwgbm9uLW9mZmljaWFsIFNE" +
		"SyBjYWxsZWQgcHNsMWdodCwgZm9yIG1vcmUgaW5mb3JtYXRpb24gdmlzaXQgaHR0cDovL3d3dy5wc2wxZ2h0LmNvbS8gLiBUaGlz" +
		"IGlzIGluIG5vIHdheSBhc3NvY2lhdGVkIHdpdGggU29ueSBDb21wdXRlciBFbnRlcnRhaW5tZW50IEluYy4sIHBsZWFzZSBkbyBu" +
		"b3QgY29udGFjdCB0aGVtIGZvciBoZWxwLCB0aGV5IHdpbGwgbm90IGJlIGFibGUgdG8gcHJvdmlkZSBpdC4AAAAAAAAAAAAAAAAA" +
		"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA" +
		"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA" +
		"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA" +
		"AAAAADAxLjgwMDAAPwAAABcBAABNYW5hR3VuWiB2MS40MAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA" +
		"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAE1B" +
		"TkFHVU5aMAAAAAAAAAAwMS4wMAAAAA==")

type pkgItem struct {
	rel   string // path inside the package
	src   string // file on the PC ("" for a folder)
	data  []byte // or the data itself
	size  uint64
	flags uint32
}

const pkgOverwrite, pkgRaw, pkgDir = 0x80000000, 0x3, 0x4

func keystream(key []byte, counter uint64, n int) []byte {
	base := make([]byte, 0, 64)
	base = append(base, key[0:8]...)
	base = append(base, key[0:8]...)
	base = append(base, key[8:16]...)
	base = append(base, key[8:16]...)
	base = append(base, make([]byte, 24)...)
	out := make([]byte, 0, (n+15)/16*16)
	ctr := make([]byte, 8)
	for i := 0; i < (n+15)/16; i++ {
		binary.BigEndian.PutUint64(ctr, counter+uint64(i))
		h := sha1.Sum(append(append([]byte{}, base...), ctr...))
		out = append(out, h[:16]...)
	}
	return out[:n]
}

func crypt(key []byte, counter uint64, data []byte) []byte {
	ks := keystream(key, counter, len(data))
	out := make([]byte, len(data))
	for i := range data {
		out[i] = data[i] ^ ks[i]
	}
	return out
}

func pad16(n uint64) uint64 { return (n + 15) &^ 15 }

func itemData(it pkgItem) ([]byte, error) {
	if it.src == "" {
		return it.data, nil
	}
	return os.ReadFile(it.src)
}

func writePkg(items []pkgItem, out string) (uint64, error) {
	n := len(items)
	off := uint64(0x20 * n)
	nameOffs := make([]uint64, n)
	for i, it := range items {
		nameOffs[i] = off
		off += pad16(uint64(len(it.rel)))
	}
	var desc, names bytes.Buffer
	for i, it := range items {
		binary.Write(&desc, binary.BigEndian, struct {
			NameOff, NameLen uint32
			DataOff, Size    uint64
			Flags, Pad       uint32
		}{uint32(nameOffs[i]), uint32(len(it.rel)), off, it.size, it.flags, 0})
		off += pad16(it.size)
	}
	for _, it := range items {
		names.WriteString(it.rel)
		names.Write(make([]byte, pad16(uint64(len(it.rel)))-uint64(len(it.rel))))
	}
	table := append(desc.Bytes(), names.Bytes()...)
	dataSize := uint64(len(table))
	for _, it := range items {
		if it.flags&0xFF == pkgRaw {
			dataSize += pad16(it.size)
		}
	}
	header := func(cid, qa, kl []byte) []byte {
		var h bytes.Buffer
		binary.Write(&h, binary.BigEndian, []uint32{0x7F504B47, 1, 0xC0, 5, 0x80, uint32(n)})
		binary.Write(&h, binary.BigEndian, []uint64{dataSize + 0x1A0, 0x140, dataSize})
		h.Write(cid)
		h.Write(qa)
		h.Write(kl)
		return h.Bytes()
	}
	// QA digest : the files, the header (IDs zero), the table
	qa := sha1.New()
	for _, it := range items {
		if it.flags&0xFF != pkgRaw {
			continue
		}
		d, err := itemData(it)
		if err != nil {
			return 0, err
		}
		qa.Write(d)
	}
	qa.Write(header(make([]byte, 0x30), make([]byte, 16), make([]byte, 16)))
	qa.Write(table)
	qaDigest := qa.Sum(nil)[:16]
	cid := make([]byte, 0x30)
	copy(cid, contentID)
	klicensee := crypt(qaDigest, 0xFFFFFFFFFFFFFFFF, make([]byte, 16))
	head := header(cid, qaDigest, klicensee)
	hs := sha1.Sum(head)
	headSHA := hs[3:19]
	var meta bytes.Buffer
	binary.Write(&meta, binary.BigEndian, []uint32{1, 4, 3, 2, 4, 5, 3, 4, 0xE, 4, 8})
	binary.Write(&meta, binary.BigEndian, []uint16{0, 0})
	binary.Write(&meta, binary.BigEndian, []uint32{uint32(dataSize), 5, 4})
	binary.Write(&meta, binary.BigEndian, []uint16{0x1061, 0})
	ms := sha1.Sum(meta.Bytes())
	metaSHA := ms[3:19]
	padEnc := crypt(metaSHA, 0, make([]byte, 0x30))
	padEnc2 := crypt(headSHA, 0, padEnc)

	f, err := os.Create(out)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	for _, b := range [][]byte{head, headSHA, padEnc2, meta.Bytes(), metaSHA, padEnc} {
		f.Write(b)
	}
	f.Write(crypt(qaDigest, 0, table))
	ctr := uint64(len(table) / 16)
	for _, it := range items {
		if it.flags&0xFF != pkgRaw {
			continue
		}
		d, err := itemData(it)
		if err != nil {
			return 0, err
		}
		d = append(d, make([]byte, pad16(uint64(len(d)))-uint64(len(d)))...)
		f.Write(crypt(qaDigest, ctr, d))
		ctr += uint64(len(d) / 16)
	}
	f.Write(make([]byte, 0x60))
	return dataSize + 0x1A0, nil
}

// ---------------------------------------------------------------- main
