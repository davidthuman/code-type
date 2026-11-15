package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/go-github/v72/github"
	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client

func index(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello, World!")
}

func someCode(w http.ResponseWriter, r *http.Request) {

	language := r.URL.Query().Get("language")
	extension := r.URL.Query().Get("extension")
	log.Println(language)
	log.Println(extension)

	client := github.NewClient(nil).WithAuthToken(os.Getenv("GITHUB_PAT"))

	repoSearch, _, err := client.Search.Repositories(context.TODO(), fmt.Sprintf("language:%s", language), &github.SearchOptions{Sort: "stars", Order: "desc"})

	if err != nil {
		log.Println(err)
		fmt.Fprint(w, err)
	}

	repo := repoSearch.Repositories[10]

	log.Println(*repo.FullName)

	codeSearch, githubResponse, _ := client.Search.Code(context.TODO(), fmt.Sprintf("extension:%s+repo:%s", extension, *repo.FullName), nil)

	defer githubResponse.Body.Close()

	body, err := io.ReadAll(githubResponse.Body)

	if err != nil {
		log.Println(err)
	}

	log.Println(githubResponse.StatusCode)
	log.Println(string(body))
	log.Println(*codeSearch.Total)

	log.Println(*repo.Owner.Login)
	log.Println(*repo.Name)

	log.Println("Total code search results", *codeSearch.Total)

	for _, codeResult := range codeSearch.CodeResults {
		log.Println(codeResult.Path)
	}


	//client.Repositories.GetContents()



	content := ""

	lines := strings.Split(string(content), "\n")

	start := rand.Intn(len(lines))

	someCode := strings.Join(lines[start:start+10], "\n")

	w.Header().Add("Access-Control-Allow-Origins", "*")

	fmt.Fprint(w, someCode)

}

func codeV2(w http.ResponseWriter, r *http.Request) {

	language := r.URL.Query().Get("language")
	extension := r.URL.Query().Get("extension")
	log.Println(language)
	log.Println(extension)

	client := github.NewClient(nil).WithAuthToken(os.Getenv("GITHUB_PAT"))

	repoSearch, _, err := client.Search.Repositories(context.TODO(), fmt.Sprintf("language:%s", language), &github.SearchOptions{Sort: "stars", Order: "desc"})

	if err != nil {
		log.Println(err)
		fmt.Fprint(w, err)
	}

	selected := rand.Intn(len(repoSearch.Repositories))

	repo := repoSearch.Repositories[selected]

	log.Println(*repo.FullName)


	code, err := searchCode(extension, *repo.FullName)

	if err != nil {
		log.Println(err)
		fmt.Fprint(w, err)
	}

	log.Println("Total code search results", *code.Total)

	w.WriteHeader(200)

	log.Println("Selecting first search result")
	selected = rand.Intn(len(code.CodeResults))
	fileResult := code.CodeResults[selected]

	downloadUrl, err := getFileMetadata(
		*fileResult.Repository.Owner.Login,
		*fileResult.Repository.Name,
		*fileResult.Path,
	)

	if err != nil {
		log.Println(err)
		fmt.Fprint(w, err)
		return
	}

	req, err := http.NewRequest("GET", downloadUrl, nil)
	if err != nil {
		log.Println(err)
		fmt.Fprint(w, err)
		return
	}

	httpClient := &http.Client{}
	resp, err := httpClient.Do(req)
	if err != nil {
		log.Println(err)
		fmt.Fprint(w, err)
		return
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println(err)
		fmt.Fprint(w, err)
		return
	}
	
	lines := strings.Split(string(body), "\n")

	start := rand.Intn(max(0, len(lines)-10))
	someCode := strings.Join(lines[start:start+min(len(lines),10)], "\n")

	w.Header().Add("Access-Control-Allow-Origins", "*")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	payload := map[string]string{
		"owner": *fileResult.Repository.Owner.Login,
		"repo": *fileResult.Repository.Name,
		"path": *fileResult.Path,
		"lineStart": strconv.Itoa(start), 
		"lineEnd": strconv.Itoa(start+min(len(lines), 10)),
		"text": someCode,
	}

	json.NewEncoder(w).Encode(payload)
}

func main() {

	os.Mkdir("/tmp/codetype", os.ModeDir)

	http.HandleFunc("/", index)
	http.HandleFunc("/test", someCode)
	http.HandleFunc("/api/v1/code", someCode)
	http.HandleFunc("/api/v2/code", codeV2)

	// Redis for cache
	rdb = redis.NewClient(&redis.Options{
		Addr:     os.Getenv("REDIS_ADDRESS"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0,
		PoolSize: 10,
		ReadTimeout: 3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})

	// Verify connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatal("Redis connection failed:", err)
	}
	log.Println("Connected to Redis")



	log.Printf("Serving on per 8080 ...")
	log.Fatal(http.ListenAndServe(":8080", nil))

}
