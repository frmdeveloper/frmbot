package downloader

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gow1/lib"
)

var polaTiktok = regexp.MustCompile(`(?i)(?:https?://)?(?:[\w-]+\.)?tiktok\.com/\S+`)

func emojiFlag(kode string) string {
	bagian := strings.Split(kode, "-")
	negara := strings.ToUpper(bagian[len(bagian)-1])
	hasil := ""
	for _, c := range negara {
		lc := []rune(strings.ToLower(string(c)))
		if len(lc) > 0 {
			hasil += string(rune(lc[0]) + 127365)
		}
	}
	return hasil
}

func acakHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func mp42mp3(buffer []byte) ([]byte, error) {
	ran := acakHex(14)
	awal := filepath.Join("sampah", ran+".mp4")
	akhir := filepath.Join("sampah", ran+".mp3")
	if err := os.MkdirAll("sampah", 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(awal, buffer, 0o644); err != nil {
		return nil, err
	}
	defer os.RemoveAll(awal)
	defer os.RemoveAll(akhir)
	_, stderr := lib.SpawnSync(fmt.Sprintf("ffmpeg -y -i %s %s", awal, akhir))
	baca, err := os.ReadFile(akhir)
	if err != nil {
		return nil, fmt.Errorf("%s", stderr)
	}
	return baca, nil
}

func kirimVideoURL(k *lib.Konteks, url, caption string) error {
	b, err := lib.AmbilURL(url, nil)
	if err != nil {
		return err
	}
	return k.Conn.SendMessage(k.M.From, lib.IsiPesan{Video: b, Caption: caption}, k.M)
}

func kirimGambarURL(k *lib.Konteks, url, caption string) error {
	b, err := lib.AmbilURL(url, nil)
	if err != nil {
		return err
	}
	return k.Conn.SendMessage(k.M.From, lib.IsiPesan{Image: b, Caption: caption}, k.M)
}

func kirimAudioURL(k *lib.Konteks, url string) error {
	b, err := lib.AmbilURL(url, nil)
	if err != nil {
		return err
	}
	return k.Conn.SendMessage(k.M.From, lib.IsiPesan{Audio: b}, k.M)
}

