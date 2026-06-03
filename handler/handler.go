package handler

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"strings"
)

type PageData struct {
	Title string
	Body  string
}

type Handler struct {
	serveDir fs.FS
}

func NewHandler() Handler {
	return Handler{
		serveDir: os.DirFS("./srv"),
	}
}

func (h Handler) HandleFunc(res http.ResponseWriter, req *http.Request) {
	path := req.PathValue("file")
	if path == "" {
		path = "index.html"
	}
	var contentType string
	split := strings.SplitAfter(path, ".")
	filetype := split[len(split)-1]
	switch filetype {
	case "js", "css":
		contentType = "text/" + filetype
		if filetype == "js" {
			contentType = "text/javascript"
		}
	case "ico":
		contentType = "image/x-icon"
	case "html":
		fallthrough
	default:
		contentType = "text/html"
	}
	file, err := fs.ReadFile(h.serveDir, path)
	if err != nil {
		res.WriteHeader(400)
		fmt.Fprint(res, "An error occurred: "+err.Error())
		return
	}
	res.Header().Set("Content-Type", contentType)
	fmt.Fprint(res, string(file))
}
