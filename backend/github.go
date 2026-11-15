package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/google/go-github/v72/github"
	"github.com/redis/go-redis/v9"
)

type GitHubFileContents struct {
	Name string `json:"name"`
	Path string `json:"path"`
	SHA string `json:"sha"`
	Size int `json:"size"`
	Url string `json:"url"`
	HtmlUrl string `json:"html_url"`
	GitUrl string `json:"git_url"`
	DownloadUrl string `json:"download_url"`
	Type string `json:"type"`
	Content string `json:"content"`
	Encoding string `json:"encoding"`
	Links struct {
		Self string `json:"self"`
		Git string `json:"git"`
		Html string `json:"html"`
	} `json:"_link"`
}

func ghSearchRepository(language string) (*github.RepositoriesSearchResult, *github.Response, error) {

	ctx := context.TODO()
	key := fmt.Sprintf("github:search:repository:language:%s", language)

	value, err := rdb.Get(ctx, key).Result()
	if err == nil {
		var cached github.RepositoriesSearchResult
		if err := json.Unmarshal([]byte(value), &cached); err == nil {
			return &cached, nil, nil
		}
		// Fall through and refetch if the cached value is corrupt.
	} else if err != redis.Nil {
		return nil, nil, err
	}

	client := github.NewClient(nil).WithAuthToken(os.Getenv("GITHUB_PAT"))
	repoSearch, resp, err := client.Search.Repositories(ctx, fmt.Sprintf("language:%s", language), &github.SearchOptions{Sort: "stars", Order: "desc"})
	if err != nil {
		return nil, resp, err
	}

	if data, err := json.Marshal(repoSearch); err == nil {
		if err := rdb.Set(ctx, key, data, 24*time.Hour).Err(); err != nil {
			log.Printf("failed to cache repository search for %s: %v", language, err)
		}
	}

	return repoSearch, resp, nil
}


func searchRepositories(language string) (*github.RepositoriesSearchResult, error) {

	url := fmt.Sprintf("https://api.github.com/search/repositories?q=language:%s&sort=stars", language)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	token := os.Getenv("GITHUN_PAT")
	if token != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	}
	req.Header.Set("Accept", "application/vnd.github+json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var repositoriesSearchResults github.RepositoriesSearchResult

	err = json.Unmarshal(body, &repositoriesSearchResults)
	if err != nil {
		return nil, err
	}

	return &repositoriesSearchResults, nil

}

func searchCode(extension, repo string) (*github.CodeSearchResult, error) {


	url := fmt.Sprintf("https://api.github.com/search/code?q=extension:%s+repo:%s", extension, repo)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	token := os.Getenv("GITHUB_PAT")

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	req.Header.Set("Accept", "application/vnd.github+json")


	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != 200 {
		log.Println(resp.StatusCode)
		log.Println(string(body))
	}

	if len(body) == 0 {
		log.Println("length of response body is zero.")
	}

	var codeSearchResults github.CodeSearchResult

	err = json.Unmarshal(body, &codeSearchResults)
	if err != nil {
		return nil, err
	}

	return &codeSearchResults, nil
}

func getFileMetadata(owner, repo, path string) (string, error) {

	client := github.NewClient(nil).WithAuthToken(os.Getenv("GITHUB_PAT"))

	repoContents, _, response, err := client.Repositories.GetContents(context.TODO(), owner, repo, path, nil)
	if err != nil {
		log.Println(err)
		return "", err
	}

	defer response.Body.Close()
	if response.StatusCode != 200 {
		var ghResponseBody []byte
		defer response.Body.Read(ghResponseBody)
		log.Println(string(ghResponseBody))
		return "", errors.New(string(ghResponseBody))
	}

	return *repoContents.DownloadURL, nil

}

func ghDownloadContent(owner, repo, file string) (string, error) {

	clientGitHub := github.NewClient(nil).WithAuthToken(os.Getenv("GITHUB_PAT"))

	log.Println("Calling DownloadContents",
		owner, 
		repo, 
		file,
	)
	content, response, err := clientGitHub.Repositories.DownloadContents(
		context.TODO(), 
		owner, 
		repo, 
		file, 
		nil,
	)

	log.Println("Checking errors for DownloadContents")
	if err != nil {
		log.Println(err)
		return "", nil
	}

	log.Println("Checking response for errors")
	if response.StatusCode != 200 {
		log.Println("GitHub Response", response)
	}

	defer response.Body.Close()

	var ghResponseBody []byte
	response.Body.Read(ghResponseBody)

	log.Println(string(ghResponseBody))

	defer content.Close()

	log.Println("Reading content bytes")
	var fileContent []byte 
	n, err := content.Read(fileContent)

	if err != nil {
		log.Println(err)
		return "", err
	}

	if n == 0 {
		log.Println("Zero bytes read")
	}

	return string(fileContent), nil

}

func getContent(repoOwner, repoName, file_name string) (string, error) {

	return "", nil
	/*
	url := fmt.Sprintf("https://api.github.com/repositories/%d/contents/%s", repo_id, file_name)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}

	token := os.Getenv("GITHUB_PAT")

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	req.Header.Set("Accept", "application/vnd.github+json")

	log.Println(req)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != 200 {
		log.Println(resp.StatusCode)
		log.Println(string(body))
	}

	if len(body) == 0 {
		log.Println("length of response body is zero.")
	}

	var gitFileContents GitHubFileContents

	err = json.Unmarshal(body, &gitFileContents)
	if err != nil {
		return "", err
	}

	clientGitHub := github.NewClient(nil).WithAuthToken(os.Getenv("GITHUB_PAT"))

	repoSearch, _, err := clientGitHub.Repositories.DownloadContents(context.TODO(), repoOwner, )
	
	
	//(context.TODO(), fmt.Sprintf("language:%s", language), &github.SearchOptions{Sort: "stars", Order: "desc"})


	github.RepositoryContent()

	resp, err = http.Get(gitFileContents.DownloadUrl)
	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	bodyContent, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != 200 {
		log.Println(resp.StatusCode)
		log.Println(string(bodyContent))
	}

	log.Println(string(bodyContent))

	return string(bodyContent), nil
	*/

}