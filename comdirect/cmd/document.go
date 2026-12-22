package cmd

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jsattler/go-comdirect/pkg/comdirect"
	"github.com/spf13/cobra"
)

var (
	documentColumns = []column[comdirect.Document]{
		{key: "id", header: "ID", value: func(d comdirect.Document) string { return d.DocumentID }},
		{key: "name", header: "NAME", value: func(d comdirect.Document) string { return d.Name }, short: shortDocumentName},
		{key: "date", header: "DATE", value: func(d comdirect.Document) string { return d.DateCreation }},
		{key: "opened", header: "OPENED", value: func(d comdirect.Document) string { return fmt.Sprintf("%t", d.DocumentMetaData.AlreadyRead) }},
		{key: "type", header: "TYPE", value: func(d comdirect.Document) string { return d.MimeType }},
	}

	documentCmd = &cobra.Command{
		Use:   "document",
		Short: "list and download postbox documents",
		RunE:  document,
	}
)

func document(cmd *cobra.Command, args []string) error {
	p, err := newPrinter(cmd, documentColumns)
	if err != nil {
		return err
	}
	client, err := initClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := contextWithTimeout(cmd)
	defer cancel()
	options := comdirect.NewOptions().
		Set(comdirect.PagingFirstQueryKey, indexFlag).
		Set(comdirect.PagingCountQueryKey, countFlag)
	documents, err := client.Documents(ctx, options)
	if err != nil {
		return err
	}

	filtered := &comdirect.Documents{Values: []comdirect.Document{}, Paging: documents.Paging}
	if len(args) != 0 {
		for _, d := range documents.Values {
			for _, a := range args {
				if a == d.DocumentID {
					filtered.Values = append(filtered.Values, d)
				}
			}
		}
	} else {
		filtered.Values = documents.Values
	}

	if downloadFlag {
		return download(cmd, client, filtered)
	}
	return p.print(result[comdirect.Document]{
		raw:     filtered,
		rows:    filtered.Values,
		caption: fmt.Sprintf("%d out of %d", len(filtered.Values), filtered.Paging.Matches),
	})
}

func download(cmd *cobra.Command, client *comdirect.Client, documents *comdirect.Documents) error {
	ctx, cancel := contextWithTimeout(cmd)
	defer cancel()
	for i, d := range documents.Values {
		err := client.DownloadDocument(ctx, &d, folderFlag)
		if err != nil {
			return fmt.Errorf("failed to download document %s: %w", d.DocumentID, err)
		}
		// TODO: think about a better solution to limit download requests to 10/sec
		if i%10 == 0 && i != 0 {
			time.Sleep(900 * time.Millisecond)
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "Download complete for document with ID %s\n", d.DocumentID)
	}
	return nil
}

func shortDocumentName(d comdirect.Document) string {
	name := strings.ReplaceAll(d.Name, " ", "-")
	if utf8.RuneCountInString(name) > 30 {
		name = truncate(name, 30) + "..."
	}
	return name
}
