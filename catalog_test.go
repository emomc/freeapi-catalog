package main

import (
	"net/url"
	"testing"
)

func TestEmbeddedCatalogSearch(t *testing.T) {
	directory, err := loadCatalog(assets)
	if err != nil {
		t.Fatal(err)
	}
	if directory.meta.Providers < 90 || directory.meta.Models < 200 {
		t.Fatalf("unexpectedly small catalog: %+v", directory.meta)
	}

	providers := directory.search(url.Values{"q": {"硅基流动"}, "view": {"providers"}})
	if providers.Total != 1 || providers.Items[0].Provider.ID != "siliconflow" {
		t.Fatalf("Chinese provider name did not match SiliconFlow: %+v", providers.Items)
	}
	models := directory.search(url.Values{"q": {"Groq gpt oss 120b"}, "provider": {"groq"}, "nocard": {"1"}})
	if models.Total != 1 || models.Items[0].Model.Name != "openai/gpt-oss-120b" {
		t.Fatalf("expected Groq model and no-card filter to match: %+v", models.Items)
	}
	if len(models.Items[0].Model.Limits) == 0 {
		t.Fatal("expected a model-level quota for Groq GPT OSS")
	}
	gemini := directory.search(url.Values{"q": {"gemini-3.5-flash-lite"}, "provider": {"google-gemini"}})
	if gemini.Total == 0 || len(gemini.Items[0].Model.Limits) != 0 || len(gemini.Items[0].Provider.Limits) == 0 {
		t.Fatal("Gemini must keep scoped provider numbers separate from the model quota")
	}
}
