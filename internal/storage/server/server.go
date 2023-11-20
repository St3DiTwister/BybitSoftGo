package server

import (
	"github.com/jlaffaye/ftp"
	"io"
	"log"
	"os"
	"time"
)

func DownloadNewVersion(versionName string) bool {
	c, err := ftp.Dial("79.133.183.98:21", ftp.DialWithTimeout(5*time.Second))
	if err != nil {
		log.Fatal(err)
		return false
	}

	err = c.Login("softuser", "mGhnxJ72e5CI79M8Ir")
	if err != nil {
		log.Fatal(err)
		return false
	}

	softName := "BybitSoft " + versionName + ".exe"
	res, err := c.Retr(softName)
	if err != nil {
		log.Fatal(err)
		return false
	}

	defer res.Close()

	outFile, err := os.Create(softName)
	if err != nil {
		log.Fatal(err)
		return false
	}

	defer outFile.Close()

	_, err = io.Copy(outFile, res)
	if err != nil {
		log.Fatal(err)
		return false
	}

	return true
}
