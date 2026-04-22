package main

type Song struct {
	Title 	 string
	Author 	 string
	Source	 string

	Metadata SongMetadata

	_ 		 struct{}
}

type SongMetadata struct {
	Tags   map[string]string

	_	   struct{}
}
