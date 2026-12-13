package fs

import (
	"crypto/sha256"
	"os"
)

func HashFiles(fps []string) (hash []byte, err error) {
	var hasher = sha256.New()
	var hashes [][]byte = make([][]byte, 0)

	for _, fp := range fps {
		var data []byte
		data, err = os.ReadFile(fp)
		if err != nil {
			return nil, err
		}
		hasher.Reset()
		_, err = hasher.Write(data)
		if err != nil {
			return nil, err
		}
		hashes = append(hashes, hasher.Sum(nil))
	}

	hasher.Reset()
	for _, hash := range hashes {
		_, err = hasher.Write(hash)
		if err != nil {
			return nil, err
		}
	}

	return hasher.Sum(nil), err
}

func HashPath(target string) (hash []byte, err error) {
	fps, err := ListFiles(target)
	if err != nil {
		return nil, err
	}
	return HashFiles(fps)
}
