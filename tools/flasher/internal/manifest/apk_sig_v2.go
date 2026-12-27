package manifest

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	OfficialKSUCertSize   = 827
	OfficialKSUCertSHA256 = "c371061b19d8c7d7d6133c6a9bafe198fa944e50c1b31c9d8daa8d7f1fc2d2d6"
	apkSigBlockV2ID       = 0x7109871a
)

var apkSigBlockMagic = []byte("APK Sig Block 42")

// APKCertResult reports ZIP structure and APK Signature Scheme v2 verification.
type APKCertResult struct {
	ValidZIP       bool   `json:"validZip"`
	ValidV2Block   bool   `json:"validV2Block"`
	CertSize       int    `json:"certSize"`
	CertSHA256     string `json:"certSha256"`
	OfficialKSUOK  bool   `json:"officialKsuOk"`
	ErrorMessage   string `json:"errorMessage,omitempty"`
}

// VerifyAPKSignV2 validates ZIP integrity and extracts the first APK v2 signer DER certificate.
func VerifyAPKSignV2(apkPath string) APKCertResult {
	res := APKCertResult{}
	zr, err := zip.OpenReader(apkPath)
	if err != nil {
		res.ErrorMessage = fmt.Sprintf("invalid ZIP/APK: %v", err)
		return res
	}
	_ = zr.Close()
	res.ValidZIP = true

	f, err := os.Open(apkPath)
	if err != nil {
		res.ErrorMessage = err.Error()
		return res
	}
	defer f.Close()

	st, err := f.Stat()
	if err != nil {
		res.ErrorMessage = err.Error()
		return res
	}
	fileSize := st.Size()
	if fileSize < 64 {
		res.ErrorMessage = "APK too small"
		return res
	}

	cdOffset, err := findZipCentralDirOffset(f, fileSize)
	if err != nil {
		res.ErrorMessage = err.Error()
		return res
	}
	if cdOffset < 32 {
		res.ErrorMessage = "APK Signing Block absent before Central Directory"
		return res
	}

	// Read footer (sizeOfBlock uint64 + 16-byte magic) immediately before Central Directory
	footer := make([]byte, 24)
	if _, err := f.ReadAt(footer, cdOffset-24); err != nil {
		res.ErrorMessage = fmt.Sprintf("read signing block footer: %v", err)
		return res
	}
	if !bytes.Equal(footer[8:24], apkSigBlockMagic) {
		res.ErrorMessage = "APK Sig Block 42 magic not found"
		return res
	}
	sizeInFooter := binary.LittleEndian.Uint64(footer[0:8])
	if sizeInFooter < 24 || int64(sizeInFooter)+8 > cdOffset {
		res.ErrorMessage = "invalid APK Signing Block size"
		return res
	}
	blockStart := cdOffset - int64(sizeInFooter) - 8
	header := make([]byte, 8)
	if _, err := f.ReadAt(header, blockStart); err != nil {
		res.ErrorMessage = fmt.Sprintf("read signing block header: %v", err)
		return res
	}
	if binary.LittleEndian.Uint64(header) != sizeInFooter {
		res.ErrorMessage = "APK Signing Block header/footer size mismatch"
		return res
	}

	pairsLen := int64(sizeInFooter) - 24
	if pairsLen <= 0 || pairsLen > 4*1024*1024 {
		res.ErrorMessage = "APK Signing Block pairs size out of range"
		return res
	}
	pairs := make([]byte, pairsLen)
	if _, err := f.ReadAt(pairs, blockStart+8); err != nil {
		res.ErrorMessage = fmt.Sprintf("read signing block pairs: %v", err)
		return res
	}

	v2Block, err := extractPairByID(pairs, apkSigBlockV2ID)
	if err != nil {
		res.ErrorMessage = err.Error()
		return res
	}
	certDER, err := extractFirstV2Cert(v2Block)
	if err != nil {
		res.ErrorMessage = err.Error()
		return res
	}

	sum := sha256.Sum256(certDER)
	hexSum := hex.EncodeToString(sum[:])
	res.ValidV2Block = true
	res.CertSize = len(certDER)
	res.CertSHA256 = hexSum
	res.OfficialKSUOK = (len(certDER) == OfficialKSUCertSize && hexSum == OfficialKSUCertSHA256)
	if !res.OfficialKSUOK {
		res.ErrorMessage = fmt.Sprintf("certificate mismatch (got %d B, sha256=%s)", len(certDER), hexSum)
	}
	return res
}

func findZipCentralDirOffset(r io.ReaderAt, fileSize int64) (int64, error) {
	searchLen := int64(65536 + 22)
	if searchLen > fileSize {
		searchLen = fileSize
	}
	buf := make([]byte, searchLen)
	if _, err := r.ReadAt(buf, fileSize-searchLen); err != nil {
		return 0, fmt.Errorf("read EOCD tail: %w", err)
	}
	sig := []byte{0x50, 0x4b, 0x05, 0x06}
	for i := len(buf) - 22; i >= 0; i-- {
		if bytes.Equal(buf[i:i+4], sig) {
			commentLen := int(binary.LittleEndian.Uint16(buf[i+20 : i+22]))
			if i+22+commentLen == len(buf) {
				return int64(binary.LittleEndian.Uint32(buf[i+16 : i+20])), nil
			}
		}
	}
	return 0, errors.New("ZIP End of Central Directory not found")
}

func extractPairByID(pairs []byte, targetID uint32) ([]byte, error) {
	pos := 0
	for pos+12 <= len(pairs) {
		entryLen := binary.LittleEndian.Uint64(pairs[pos : pos+8])
		pos += 8
		if entryLen < 4 || uint64(pos)+entryLen > uint64(len(pairs)) {
			return nil, errors.New("malformed APK Signing Block pair")
		}
		id := binary.LittleEndian.Uint32(pairs[pos : pos+4])
		val := pairs[pos+4 : pos+int(entryLen)]
		pos += int(entryLen)
		if id == targetID {
			return val, nil
		}
	}
	return nil, errors.New("APK Signature Scheme v2 block (0x7109871a) not found")
}

func readLenPrefixed(b []byte) (item []byte, rest []byte, err error) {
	if len(b) < 4 {
		return nil, nil, errors.New("truncated length-prefixed field")
	}
	n := int(binary.LittleEndian.Uint32(b[:4]))
	if n < 0 || 4+n > len(b) {
		return nil, nil, errors.New("length-prefixed field out of bounds")
	}
	return b[4 : 4+n], b[4+n:], nil
}

func extractFirstV2Cert(v2Block []byte) ([]byte, error) {
	signers, _, err := readLenPrefixed(v2Block)
	if err != nil {
		return nil, fmt.Errorf("parse v2 signers: %w", err)
	}
	firstSigner, _, err := readLenPrefixed(signers)
	if err != nil {
		return nil, fmt.Errorf("parse first signer: %w", err)
	}
	signedData, _, err := readLenPrefixed(firstSigner)
	if err != nil {
		return nil, fmt.Errorf("parse signedData: %w", err)
	}
	// signedData = digests, certificates, additionalAttributes
	_, rest, err := readLenPrefixed(signedData) // skip digests
	if err != nil {
		return nil, fmt.Errorf("skip digests: %w", err)
	}
	certs, _, err := readLenPrefixed(rest)
	if err != nil {
		return nil, fmt.Errorf("parse certificates: %w", err)
	}
	firstCert, _, err := readLenPrefixed(certs)
	if err != nil {
		return nil, fmt.Errorf("parse first cert: %w", err)
	}
	return firstCert, nil
}
