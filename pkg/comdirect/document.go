package comdirect

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/jsattler/go-comdirect/internal/mediatype"
)

type Document struct {
	DocumentID       string           `json:"documentId"`
	Name             string           `json:"name"`
	DateCreation     string           `json:"dateCreation"`
	MimeType         string           `json:"mimeType"`
	Deletable        bool             `json:"deletable"`
	Advertisement    bool             `json:"advertisement"`
	DocumentMetaData DocumentMetaData `json:"documentMetaData"`
}

type Documents struct {
	Paging Paging     `json:"paging"`
	Values []Document `json:"values"`
}

type DocumentMetaData struct {
	Archived          bool `json:"archived"`
	AlreadyRead       bool `json:"alreadyRead"`
	PreDocumentExists bool `json:"predocumentExists"`
}

func (c *Client) Documents(ctx context.Context, options ...Options) (*Documents, error) {
	documents := &Documents{}
	err := c.get(ctx, "/messages/clients/user/v2/documents", options, documents)
	return documents, err
}

func (c *Client) DownloadDocument(ctx context.Context, document *Document, folder string) error {
	if !c.IsAuthenticated() {
		return errNotAuthenticated
	}
	info, err := requestInfoJSON(c.authentication.sessionID)
	if err != nil {
		return err
	}

	u := c.http.apiURL(fmt.Sprintf("/messages/v2/documents/%s", document.DocumentID))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}
	req.Header = http.Header{
		AcceptHeaderKey:          {document.MimeType},
		ContentTypeHeaderKey:     {mediatype.ApplicationJson},
		AuthorizationHeaderKey:   {BearerPrefix + c.authentication.accessToken.AccessToken},
		HttpRequestInfoHeaderKey: {string(info)},
	}
	res, err := c.http.do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if folder == "" {
		folder, err = os.Getwd()
		if err != nil {
			return err
		}
	}

	ext := strings.Split(document.MimeType, "/")
	fileName := strings.ReplaceAll(document.Name, " ", "_")
	file, err := os.Create(folder + "/" + document.DateCreation + "-" + fileName + "." + ext[1])
	if err != nil {
		return err
	}

	if _, err = io.Copy(file, res.Body); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}
