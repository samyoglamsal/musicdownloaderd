# musicdownloaderd
Daemon for the music-downloader extension

# Installation
1. Ensure you have `yt-dlp` installed on your machine and added to your PATH.
2. (Recommended) Install a JavaScript runtime environment as mentioned [here](https://github.com/yt-dlp/yt-dlp/wiki/EJSa)

## Data
Each request is stored within an SQLite table for auditing.

## Routes
`POST /download-song`: Accepts a request to download a song given a URL from a source supported by Youtube DLP.

