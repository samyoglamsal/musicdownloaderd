package main

func main() {
	s := Song{
		Author: "Getter Jaani",
		Title: "Rockefeller Street (Nightcore)",
		Source: "https://www.youtube.com/watch?v=7UuHyBsUSB8",
	}
	d := Downloader{
		OutputDirectory: "output",
	}
	d.Download(&s)
}
