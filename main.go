package main

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/playwright-community/playwright-go"
)

func main() {
	urls := []string{
		"https://cmlabs.co",
		"https://sequence.day",
		"https://news.ycombinator.com",
	}

	outDir := "output"
	if err := os.MkdirAll(outDir, 0755); err != nil {
		log.Fatalf("could not create output dir: %v", err)
	}

	err := playwright.Install()
	if err != nil {
		log.Printf("Warning: couldn't install playwright dependencies (you might have them already): %v", err)
	}

	pw, err := playwright.Run()
	if err != nil {
		log.Fatalf("could not start playwright: %v", err)
	}
	defer pw.Stop()

	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(true),
	})
	if err != nil {
		log.Fatalf("could not launch browser: %v", err)
	}
	defer browser.Close()

	for _, u := range urls {
		fmt.Printf("Crawling %s...\n", u)
		
		page, err := browser.NewPage()
		if err != nil {
			log.Printf("could not create page for %s: %v", u, err)
			continue
		}

		if _, err = page.Goto(u, playwright.PageGotoOptions{
			WaitUntil: playwright.WaitUntilStateNetworkidle,
		}); err != nil {
			log.Printf("could not goto %s: %v", u, err)
			page.Close()
			continue
		}

		htmlContent, err := page.Content()
		if err != nil {
			log.Printf("could not get content for %s: %v", u, err)
			page.Close()
			continue
		}

		parsedURL, err := url.Parse(u)
		if err != nil {
			log.Printf("Invalid URL %s: %v", u, err)
			page.Close()
			continue
		}
		
		hostname := parsedURL.Hostname()
		filename := strings.ReplaceAll(hostname, ".", "_") + ".html"
		outputFilePath := filepath.Join(outDir, filename)
		
		err = os.WriteFile(outputFilePath, []byte(htmlContent), 0644)
		if err != nil {
			log.Printf("Error writing file for %s: %v\n", u, err)
		} else {
			fmt.Printf("Saved HTML of %s to %s\n", u, outputFilePath)
		}
		
		page.Close()
	}
	
	fmt.Println("Crawling completed successfully.")
}
