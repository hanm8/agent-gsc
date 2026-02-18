package gsc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"google.golang.org/api/webmasters/v3"
)

// Client wraps the webmasters/v3 service.
type Client struct {
	svc        *webmasters.Service
	httpClient *http.Client
}

// New creates a Client from an authenticated http.Client.
func New(httpClient *http.Client) (*Client, error) {
	svc, err := webmasters.New(httpClient)
	if err != nil {
		return nil, err
	}
	return &Client{svc: svc, httpClient: httpClient}, nil
}

// --- Sites ---

func (c *Client) SitesList() (*webmasters.SitesListResponse, error) {
	return c.svc.Sites.List().Do()
}

func (c *Client) SitesGet(siteURL string) (*webmasters.WmxSite, error) {
	return c.svc.Sites.Get(siteURL).Do()
}

func (c *Client) SitesAdd(siteURL string) error {
	return c.svc.Sites.Add(siteURL).Do()
}

func (c *Client) SitesDelete(siteURL string) error {
	return c.svc.Sites.Delete(siteURL).Do()
}

// --- Search Analytics ---

// QueryRequest mirrors the searchAnalytics.query API request body.
type QueryRequest struct {
	StartDate             string                 `json:"startDate"`
	EndDate               string                 `json:"endDate"`
	Dimensions            []string               `json:"dimensions,omitempty"`
	Type                  string                 `json:"type,omitempty"`
	DimensionFilterGroups []DimensionFilterGroup `json:"dimensionFilterGroups,omitempty"`
	AggregationType       string                 `json:"aggregationType,omitempty"`
	DataState             string                 `json:"dataState,omitempty"`
	RowLimit              int64                  `json:"rowLimit,omitempty"`
	StartRow              int64                  `json:"startRow,omitempty"`
}

type DimensionFilterGroup struct {
	Filters []DimensionFilter `json:"filters"`
}

type DimensionFilter struct {
	Dimension  string `json:"dimension"`
	Operator   string `json:"operator"`
	Expression string `json:"expression"`
}

func (c *Client) Query(siteURL string, req *QueryRequest) (*webmasters.SearchAnalyticsQueryResponse, error) {
	apiReq := &webmasters.SearchAnalyticsQueryRequest{
		StartDate:       req.StartDate,
		EndDate:         req.EndDate,
		Dimensions:      req.Dimensions,
		SearchType:      req.Type,
		AggregationType: req.AggregationType,
		DataState:       req.DataState,
		RowLimit:        req.RowLimit,
		StartRow:        req.StartRow,
	}
	for _, g := range req.DimensionFilterGroups {
		fg := &webmasters.ApiDimensionFilterGroup{}
		for _, f := range g.Filters {
			fg.Filters = append(fg.Filters, &webmasters.ApiDimensionFilter{
				Dimension:  f.Dimension,
				Operator:   f.Operator,
				Expression: f.Expression,
			})
		}
		apiReq.DimensionFilterGroups = append(apiReq.DimensionFilterGroups, fg)
	}
	return c.svc.Searchanalytics.Query(siteURL, apiReq).Do()
}

// --- URL Inspection (raw HTTP — newer endpoint not in webmasters/v3) ---

type InspectRequest struct {
	InspectionURL string `json:"inspectionUrl"`
	SiteURL       string `json:"siteUrl"`
	LanguageCode  string `json:"languageCode,omitempty"`
}

func (c *Client) Inspect(req *InspectRequest) (map[string]any, error) {
	body, _ := json.Marshal(req)
	httpReq, err := http.NewRequestWithContext(
		context.Background(),
		"POST",
		"https://searchconsole.googleapis.com/v1/urlInspection/index:inspect",
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(raw))
	}

	var result map[string]any
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// --- Sitemaps ---

func (c *Client) SitemapsList(siteURL string) (*webmasters.SitemapsListResponse, error) {
	return c.svc.Sitemaps.List(siteURL).Do()
}

func (c *Client) SitemapsGet(siteURL, feedpath string) (*webmasters.WmxSitemap, error) {
	return c.svc.Sitemaps.Get(siteURL, feedpath).Do()
}

func (c *Client) SitemapsSubmit(siteURL, feedpath string) error {
	return c.svc.Sitemaps.Submit(siteURL, feedpath).Do()
}

func (c *Client) SitemapsDelete(siteURL, feedpath string) error {
	return c.svc.Sitemaps.Delete(siteURL, feedpath).Do()
}
