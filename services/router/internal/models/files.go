package models

type Blob struct {
	ContentType  string `header:"Content-Type" doc:"Media type from the file extension: text/markdown for .md, application/octet-stream when the extension is unknown"`
	ETag         string `header:"ETag" doc:"Strong validator: the sha256: content digest of the file, in quotes"`
	CacheControl string `header:"Cache-Control" doc:"public for files of public skills, private otherwise; max-age=300 when version is omitted, or max-age=31536000 and immutable when version is given"`
	Body         []byte
}
