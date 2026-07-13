package core

type Comics struct {
	ID  int    `json:"id"`
	URL string `json:"url"`
}

type ComicsWithWords struct {
	ID    int
	URL   string
	Words []string
}
