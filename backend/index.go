package main

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func DownloadRepo(repoName, tarballURL string) (string, error) {

	// Check cache

	_, found := cache.Get(repoName)

	//_, err := os.Stat(fmt.Sprintf("/tmp/codetype/%s.tar.gz", strings.ReplaceAll(repoName, "/", "_")))

	if !found {
		log.Println("Tarball does not exist")

		out, err := os.Create(fmt.Sprintf("/tmp/codetype/%s.tar.gz", strings.ReplaceAll(repoName, "/", "_")))
		if err != nil {
			return "", err
		}
		defer out.Close()

		response, err := http.Get(tarballURL)
		if err != nil {
			return "", err
		}
		defer response.Body.Close()

		_, err = io.Copy(out, response.Body)
		if err != nil {
			return "", err
		}

		file, err := os.Open(fmt.Sprintf("/tmp/codetype/%s.tar.gz", strings.ReplaceAll(repoName, "/", "_")))
		if err != nil {
			return "", err
		}

		uncompressedStream, err := gzip.NewReader(file)
		if err != nil {
			return "", err
			//log.Fatal("ExtractTarGz: NewReader failed")
		}

		tarReader := tar.NewReader(uncompressedStream)

		topDirectoryPath := ""

		for {
			header, err := tarReader.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return "", err
				//log.Fatalf("ExtractTarGz: Next() failed: %s", err.Error())
			}

			switch header.Typeflag {
			case tar.TypeDir:
				if topDirectoryPath == "" {
					topDirectoryPath = fmt.Sprintf("/tmp/codetype/%s", header.Name)
					cache.Set(repoName, []byte(topDirectoryPath))
				}
				if err := os.Mkdir(fmt.Sprintf("/tmp/codetype/%s", header.Name), 0755); err != nil {
					if err.Error() == fmt.Sprintf("mkdir /tmp/codetype/%s: file exists", header.Name) {
						return fmt.Sprintf("/tmp/codetype/%s", header.Name), nil
					}
					return "", err
					//log.Fatalf("ExtractTarGz: Mkdir() failed: %s", err.Error())
				}
			case tar.TypeReg:
				outFile, err := os.Create(fmt.Sprintf("/tmp/codetype/%s", header.Name))
				if err != nil {
					return "", err
					//log.Fatalf("ExtractTarGz: Create() failed: %s", err.Error())
				}
				if _, err := io.Copy(outFile, tarReader); err != nil {
					return "", err
					//log.Fatalf("ExtractTarGz: Copy() failed: %s", err.Error())
				}
				outFile.Close()
			default:
				log.Printf("ExtractTarGz: unknown type: %b in %s", header.Typeflag, header.Name)
			}
		}

	}

	value, _ := cache.Get(repoName)

	return string(value), nil

}

func Map[T, V any](ts []T, fn func(T) V) []V {
	result := make([]V, len(ts))
	for i, t := range ts {
		result[i] = fn(t)
	}
	return result
}

func IndexRepo(repoPath, fileExtension string) ([]string, error) {

	//cmd := exec.Command("grep", "-r", "--include=\"*.go\"", "\"func\"", repoPath)

	/*
		cmd := exec.Command("find", repoPath, "-iname", "\"*.go\"")

		log.Println(cmd)

		output, err := cmd.CombinedOutput()
		if err != nil {
			fmt.Println(fmt.Sprint(err) + ": " + string(output))
			return nil, err
		}

		fmt.Println("Result: " + string(output))
	*/

	files := []string{}

	err := filepath.Walk(repoPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		index := strings.LastIndex(info.Name(), ".")
		if index == -1 {
			return nil
		}
		if strings.Contains(info.Name()[index:], ".go") {
			// fmt.Printf("File Name: %s\n", info.Name())
			files = append(files, path)
		}

		return nil
	})
	if err != nil {
		return files, err
	}

	return files, nil

}

//func GitClone(repoName string)