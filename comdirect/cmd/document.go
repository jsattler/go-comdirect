package cmd

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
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
		Use:     "document",
		Aliases: []string{"documents", "docs", "doc"},
		Short:   "list and download postbox documents",
		RunE:    legacyDocument,
	}

	documentListCmd = &cobra.Command{
		Use:   "list",
		Short: "list postbox documents",
		Args:  cobra.NoArgs,
		RunE:  documentList,
	}

	documentDownloadCmd = &cobra.Command{
		Use:   "download",
		Short: "download postbox documents",
		Long:  "Download postbox documents. Existing files are overwritten.",
		Args:  cobra.NoArgs,
		RunE:  documentDownload,
	}
)

// maxDocumentCount is the highest paging-count the API accepts for documents.
const maxDocumentCount = 1000

func documentList(cmd *cobra.Command, args []string) error {
	p, err := newPrinter(cmd, documentColumns)
	if err != nil {
		return err
	}
	limit, err := resultLimit()
	if err != nil {
		return err
	}
	client, err := newClient(cmd)
	if err != nil {
		return err
	}
	documents, err := fetchDocuments(cmd, client, limit)
	if err != nil {
		return err
	}
	return printDocuments(p, documents)
}

func printDocuments(p *printer[comdirect.Document], documents *comdirect.Documents) error {
	return p.print(result[comdirect.Document]{
		raw:     documents,
		rows:    documents.Values,
		caption: fmt.Sprintf("%d out of %d", len(documents.Values), documents.Paging.Matches),
	})
}

// fetchDocuments returns up to limit documents, or all if limit is 0.
func fetchDocuments(cmd *cobra.Command, client apiClient, limit int) (*comdirect.Documents, error) {
	values, matches, err := fetchPages(limit, func(first int) ([]comdirect.Document, comdirect.Paging, error) {
		count := maxDocumentCount
		if limit > 0 {
			count = min(count, limit-first)
		}
		page, err := requestDocuments(cmd, client, first, count)
		if err != nil {
			return nil, comdirect.Paging{}, err
		}
		return page.Values, page.Paging, nil
	})
	if err != nil {
		return nil, err
	}
	return &comdirect.Documents{Values: values, Paging: comdirect.Paging{Matches: matches}}, nil
}

func requestDocuments(cmd *cobra.Command, client apiClient, first, count int) (*comdirect.Documents, error) {
	return request(cmd, func(ctx context.Context) (*comdirect.Documents, error) {
		return client.Documents(ctx, comdirect.NewOptions().
			Set(comdirect.PagingFirstQueryKey, fmt.Sprint(first)).
			Set(comdirect.PagingCountQueryKey, fmt.Sprint(count)))
	})
}

func documentDownload(cmd *cobra.Command, args []string) error {
	if err := checkFolder(folderFlag); err != nil {
		return err
	}
	client, err := newClient(cmd)
	if err != nil {
		return err
	}
	documents, err := fetchDocuments(cmd, client, 0)
	if err != nil {
		return err
	}
	all := uniqueDocumentNames(documents.Values)
	if allFlag {
		return download(cmd, client, all)
	}

	targets := documentTargets(documents.Values)
	var ids []string
	for _, value := range documentFlag {
		id, err := resolveTarget("document", value, targets)
		if err != nil {
			return err
		}
		ids = append(ids, id)
	}
	return download(cmd, client, slices.DeleteFunc(all, func(d comdirect.Document) bool {
		return !slices.Contains(ids, d.DocumentID)
	}))
}

func checkFolder(folder string) error {
	if folder == "" {
		return nil
	}
	info, err := os.Stat(folder)
	if err != nil {
		return usageErrorf("invalid download folder: %w", err)
	}
	if !info.IsDir() {
		return usageErrorf("invalid download folder: %s is not a directory", folder)
	}
	return nil
}

// uniqueDocumentNames returns a copy of the documents that adds the document ID to names that
// occur more than once on a day, as their files would overwrite each other.
func uniqueDocumentNames(documents []comdirect.Document) []comdirect.Document {
	key := func(d comdirect.Document) string {
		return strings.ToLower(d.DateCreation + "\x00" + d.Name + "\x00" + d.MimeType)
	}
	counts := map[string]int{}
	for _, d := range documents {
		counts[key(d)]++
	}
	unique := slices.Clone(documents)
	for i, d := range documents {
		if counts[key(d)] > 1 {
			unique[i].Name += "-" + d.DocumentID
		}
	}
	return unique
}

func download(cmd *cobra.Command, client apiClient, documents []comdirect.Document) error {
	for _, d := range documents {
		_, err := request(cmd, func(ctx context.Context) (struct{}, error) {
			return struct{}{}, client.DownloadDocument(ctx, &d, folderFlag)
		})
		if err != nil {
			return fmt.Errorf("failed to download document %s: %w", d.DocumentID, err)
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "Download complete for document with ID %s\n", d.DocumentID)
	}
	return nil
}

// legacyDocument supports positional document IDs, which are only searched in the current page,
// and the --download, --folder, --index and --count flags.
func legacyDocument(cmd *cobra.Command, args []string) error {
	replacement := "comdirect document list"
	if downloadFlag {
		replacement = "comdirect document download"
	}
	warnDeprecated(cmd, replacement)

	p, err := newPrinter(cmd, documentColumns)
	if err != nil {
		return err
	}
	client, err := newClient(cmd)
	if err != nil {
		return err
	}
	documents, err := requestDocuments(cmd, client, indexFlag, countFlag)
	if err != nil {
		return err
	}
	if len(args) != 0 {
		documents.Values = slices.DeleteFunc(documents.Values, func(d comdirect.Document) bool {
			return !slices.Contains(args, d.DocumentID)
		})
		if len(documents.Values) == 0 {
			return targetErrorf("no matching document found in the first %d documents, use '%s' to search all", indexFlag+countFlag, "comdirect document download --document <id>")
		}
	}
	if downloadFlag {
		return download(cmd, client, uniqueDocumentNames(documents.Values))
	}
	return printDocuments(p, documents)
}

func shortDocumentName(d comdirect.Document) string {
	name := strings.ReplaceAll(d.Name, " ", "-")
	if utf8.RuneCountInString(name) > 30 {
		name = truncate(name, 30) + "..."
	}
	return name
}
