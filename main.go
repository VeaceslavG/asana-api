package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func saveAndPrintJSON(folder string, name string, data interface{}) error {
	// if the folder doesn't exist
	if _, err := os.Stat(folder); os.IsNotExist(err) {
		os.MkdirAll(folder, 0755)
	}

	jsonData, err := json.MarshalIndent(data, "", " ")
	if err != nil {
		return err
	}

	filePath := fmt.Sprintf("%s/%s.json", folder, name)
	if err := os.WriteFile(filePath, jsonData, 0755); err != nil {
		return err
	}

	fmt.Println(string(jsonData))

	return nil
}

func fetchProjects(token, workspaceGID string) ([]map[string]interface{}, error) {
	url := fmt.Sprintf("https://app.asana.com/api/1.0/projects?workspace=%s", workspaceGID)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("Authorization", "Bearer "+token)
	req.Header.Add("Accept", "application/json")

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return nil, fmt.Errorf("Failed to fetch projects: %s", res.Status)
	}

	body, _ := io.ReadAll(res.Body)
	var resp struct {
		Data []map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}

	return resp.Data, nil
}

func fetchUsers(token, workspaceGID string) ([]map[string]interface{}, error) {
	url := fmt.Sprintf("https://app.asana.com/api/1.0/users?workspace=%s", workspaceGID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("Authorization", "Bearer "+token)
	req.Header.Add("Accept", "application/json")

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return nil, fmt.Errorf("Failed to fetch projects: %s", res.Status)
	}

	body, _ := io.ReadAll(res.Body)
	var resp struct {
		Data []map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}

	return resp.Data, nil
}

func runExtractor(token, workspaceGID, outputDir string) {
	projects, err := fetchProjects(token, workspaceGID)
	if err != nil {
		log.Println("Err fetching products:", err)
	} else {
		for _, p := range projects {
			saveAndPrintJSON(outputDir+"/projects", p["gid"].(string), p)
		}
		log.Printf("Saved %d projects\n", len(projects))
	}

	users, err := fetchUsers(token, workspaceGID)
	if err != nil {
		log.Println("Err fetching users:", err)
	} else {
		for _, p := range users {
			saveAndPrintJSON(outputDir+"/users", p["gid"].(string), p)
		}
		log.Printf("Saved %d users\n", len(users))
	}
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	token := os.Getenv("ASANA_TOKEN")
	workspaceGID := os.Getenv("WORKSPACE_GID")
	outputDir := os.Getenv("OUTPUT_DIR")
	if outputDir == "" {
		outputDir = "output"
	}

	if token == "" || workspaceGID == "" {
		log.Fatal("set ASANA_TOKEN and WORKSPACE_GID")
	}

	runExtractor(token, workspaceGID, outputDir)

	// periodic extraction
	ticker := time.NewTicker(5 * time.Minute)

	defer ticker.Stop()

	for range ticker.C {
		runExtractor(token, workspaceGID, outputDir)
	}
}
