package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

const hubRepo = "https://github.com/pacocartones/free-llm-api-hub"
const inferenceRepo = "https://github.com/surendranb/free-inference"

type quota struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type provider struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Aliases         string   `json:"-"`
	Tier            string   `json:"tier"`
	Summary         string   `json:"summary"`
	Rate            string   `json:"rate"`
	Notes           string   `json:"notes"`
	Expires         string   `json:"expires"`
	Modalities      []string `json:"modalities"`
	Docs            string   `json:"docs"`
	ModelDocs       string   `json:"modelDocs"`
	KeyURL          string   `json:"keyUrl"`
	BaseURL         string   `json:"baseUrl"`
	Source          string   `json:"source"`
	Checked         string   `json:"checked"`
	Verified        *bool    `json:"verified"`
	NoExpiry        bool     `json:"noExpiry"`
	Card            *bool    `json:"card"`
	CardSource      string   `json:"cardSource"`
	Phone           *bool    `json:"phone"`
	OpenAI          *bool    `json:"openai"`
	Commercial      string   `json:"commercial"`
	CommercialTerms string   `json:"commercialTerms"`
	Limits          []quota  `json:"limits"`
	LimitScope      string   `json:"limitScope"`
	LimitDocs       string   `json:"limitDocs"`
	ModelCount      int      `json:"modelCount"`
}

type model struct {
	Name       string   `json:"name"`
	Tier       string   `json:"tier"`
	Modalities []string `json:"modalities"`
	Cost       string   `json:"cost"`
	Context    string   `json:"context"`
	Checked    string   `json:"checked"`
	Docs       string   `json:"docs"`
	Source     string   `json:"source"`
	Scope      string   `json:"scope"`
	Limits     []quota  `json:"limits"`
}

type entry struct {
	Provider *provider `json:"provider"`
	Model    *model    `json:"model,omitempty"`
}

type catalog struct {
	providers []entry
	models    []entry
	meta      metadata
}

type option struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type metadata struct {
	Providers int      `json:"providers"`
	Models    int      `json:"models"`
	Recurring int      `json:"recurring"`
	HubDate   string   `json:"hubDate"`
	ModelDate string   `json:"modelDate"`
	Options   []option `json:"options"`
}

type searchResult struct {
	Meta  metadata `json:"meta"`
	Items []entry  `json:"items"`
	Total int      `json:"total"`
	Page  int      `json:"page"`
	Pages int      `json:"pages"`
}

type hubProvider struct {
	ID         string   `json:"slug"`
	Name       string   `json:"name"`
	Kind       string   `json:"free_type"`
	Summary    string   `json:"free_tier"`
	Rate       string   `json:"rate_limits"`
	Notes      string   `json:"notes"`
	Expires    string   `json:"expires"`
	Modalities []string `json:"modalities"`
	Models     []string `json:"models_free"`
	Docs       string   `json:"docs_url"`
	ModelDocs  string   `json:"models_url"`
	KeyURL     string   `json:"keys_url"`
	BaseURL    string   `json:"openai_base_url"`
	Checked    string   `json:"last_verified"`
	Verified   *bool    `json:"verified"`
	NoExpiry   *struct {
		Source string `json:"source"`
	} `json:"no_expiry"`
	Card            *bool           `json:"card_required"`
	Phone           *bool           `json:"phone_required"`
	OpenAI          *bool           `json:"openai_compatible"`
	Commercial      json.RawMessage `json:"commercial_ok"`
	CommercialTerms string          `json:"commercial_ok_condition"`
	Limits          struct {
		RPM           int    `json:"requests_per_minute"`
		RPD           int    `json:"requests_per_day"`
		RPS           int    `json:"requests_per_second"`
		RequestsMonth int    `json:"requests_per_month"`
		TPD           int    `json:"tokens_per_day"`
		TokensMonth   int    `json:"tokens_per_month"`
		Scope         string `json:"scope"`
		Source        string `json:"source"`
	} `json:"free_limits"`
}

type inferenceProvider struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Kind    string `json:"free_type"`
	Notes   string `json:"notes"`
	Checked string `json:"verified"`
	Docs    string `json:"docs_url"`
	Access  string `json:"access_method"`
	BaseURL string `json:"base_url"`
	Status  string `json:"status"`
	Card    *bool  `json:"card_required"`
	Models  []struct {
		Name     string `json:"name"`
		Cost     string `json:"cost"`
		Context  string `json:"context"`
		Modality string `json:"modality"`
		RPM      string `json:"rpm"`
		TPM      string `json:"tpm"`
		RPD      string `json:"rpd"`
		TPD      string `json:"tpd"`
		Checked  string `json:"verified"`
	} `json:"models"`
}

var hubIDs = map[string]string{
	"Synap by Linkrra": "synap", "Google AI Studio (Gemini API)": "google-gemini",
	"Cloudflare Workers AI": "cloudflare-workers-ai", "SambaNova Cloud": "sambanova",
	"NVIDIA NIM (build.nvidia.com)": "nvidia-nim", "Z.AI (Zhipu)": "zai-glm",
	"OVHcloud AI Endpoints": "ovhcloud-ai-endpoints", "Kilo Gateway": "kilo-gateway",
	"Liquid AI": "liquid-ai",
}

var aliases = map[string]string{
	"google-gemini": "谷歌 AI Studio Gemma", "groq": "LPU",
	"openrouter": "开放路由", "cloudflare-workers-ai": "Cloudflare CF 工人 AI",
	"zai-glm": "智谱 智谱清言 BigModel GLM Zhipu", "siliconflow": "硅基流动 硅基",
	"modelscope": "魔搭 魔搭社区 阿里", "alibaba-model-studio": "阿里 阿里云 百炼 通义 千问 Qwen",
	"alibaba-dashscope-bailian": "阿里 阿里云 百炼 通义 千问 Qwen 国内", "nvidia-nim": "英伟达 NVIDIA",
	"tencent-hunyuan": "腾讯 混元", "sambanova": "SambaNova", "scnet": "国家超算 超算互联网",
	"byteplus-modelark": "字节 火山方舟 豆包 国际版", "amd-developer-cloud": "AMD",
}

var modalityNames = map[string]string{
	"text": "文本 对话 聊天 翻译", "code": "代码 编程", "reasoning": "推理 思考",
	"vision": "视觉 看图 图像识别 多模态", "image": "生图 图片 图像生成",
	"audio": "音频 语音", "stt": "语音识别 转写 音频", "tts": "语音合成 音频",
	"embeddings": "向量 嵌入", "rerank": "重排序", "ocr": "文字识别 OCR",
	"video": "视频", "moderation": "内容审核",
}

var featured = []string{
	"openrouter", "groq", "google-gemini", "zai-glm", "siliconflow", "cloudflare-workers-ai",
	"modelscope", "sambanova", "huggingface", "cohere", "mistral-la-plateforme", "alibaba-model-studio",
}

func loadCatalog(files fs.FS) (catalog, error) {
	var hub struct {
		Generated string        `json:"generated"`
		Providers []hubProvider `json:"providers"`
	}
	var inference struct {
		Checked   string              `json:"verified"`
		Providers []inferenceProvider `json:"providers"`
	}
	if err := readJSON(files, "data/hub.json", &hub); err != nil {
		return catalog{}, err
	}
	if err := readJSON(files, "data/inference.json", &inference); err != nil {
		return catalog{}, err
	}
	if len(hub.Providers) == 0 || len(inference.Providers) == 0 {
		return catalog{}, fmt.Errorf("数据快照没有供应商记录")
	}
	result := catalog{meta: metadata{HubDate: hub.Generated, ModelDate: inference.Checked}}
	providers := make(map[string]*provider)
	modelNames := make(map[string]bool)
	addModel := func(p *provider, m model) {
		name := strings.TrimSpace(m.Name)
		key := p.ID + ":" + slug(name)
		if name == "" || modelNames[key] {
			return
		}
		m.Name = name
		modelNames[key] = true
		p.ModelCount++
		for _, modality := range m.Modalities {
			if !has(p.Modalities, modality) {
				p.Modalities = append(p.Modalities, modality)
			}
		}
		result.models = append(result.models, entry{Provider: p, Model: &m})
	}
	for _, item := range hub.Providers {
		p := &provider{
			ID: item.ID, Name: item.Name, Aliases: aliases[item.ID], Tier: hubTier(item.Kind),
			Summary: item.Summary, Rate: item.Rate, Notes: item.Notes, Expires: item.Expires,
			Modalities: item.Modalities, Docs: item.Docs, ModelDocs: item.ModelDocs,
			KeyURL: item.KeyURL, BaseURL: item.BaseURL, Source: hubRepo, Checked: item.Checked,
			Verified: item.Verified, NoExpiry: item.NoExpiry != nil, Card: item.Card, Phone: item.Phone,
			OpenAI: item.OpenAI, Commercial: commercialStatus(item.Commercial), CommercialTerms: item.CommercialTerms,
			LimitScope: item.Limits.Scope, LimitDocs: item.Limits.Source,
		}
		p.Limits = numericQuotas(item)
		providers[p.ID] = p
		result.providers = append(result.providers, entry{Provider: p})
	}
	for _, item := range inference.Providers {
		if item.Access != "api_key" || item.Status != "active" || item.BaseURL == "" || item.Name == "OpenCode Zen" {
			continue
		}
		id := first(hubIDs[item.Name], slug(item.Name))
		p := providers[id]
		tier := inferenceTier(item.Kind)
		if p == nil {
			p = &provider{ID: id, Name: item.Name, Aliases: aliases[id], Tier: tier, Summary: item.Notes,
				Docs: first(item.Docs, item.URL), BaseURL: item.BaseURL, Card: item.Card,
				Source: inferenceRepo, Checked: item.Checked}
			providers[p.ID] = p
			result.providers = append(result.providers, entry{Provider: p})
		} else {
			p.Aliases += " " + item.Name
			p.BaseURL = first(p.BaseURL, item.BaseURL)
			if p.Card == nil && item.Card != nil {
				p.Card = item.Card
				p.CardSource = inferenceRepo
			}
		}
		for _, info := range item.Models {
			if replacedGemini(id, info.Name) {
				continue
			}
			m := model{
				Name: info.Name, Tier: modelTier(info.Cost, tier, p.Tier), Cost: info.Cost,
				Context: known(info.Context), Modalities: modelModalities(info.Modality),
				Checked: first(info.Checked, item.Checked), Docs: first(item.Docs, p.ModelDocs, p.Docs, item.URL),
				Scope: "模型目录列出的限额。共享范围及适用条件见来源。", Source: inferenceRepo,
			}
			m.Limits = modelQuotas(p.ID, info.RPM, info.TPM, info.RPD, info.TPD)
			if len(m.Limits) == 0 {
				m.Scope = "模型目录未列出独立数字。供应商额度及限制列于下方。"
			}
			addModel(p, m)
		}
	}
	for _, item := range hub.Providers {
		p := providers[item.ID]
		for _, name := range item.Models {
			if replacedGemini(item.ID, name) {
				continue
			}
			var modalities []string
			if len(p.Modalities) == 1 {
				modalities = p.Modalities
			}
			addModel(p, model{Name: name, Tier: p.Tier, Modalities: modalities, Checked: item.Checked, Docs: first(p.ModelDocs, p.Docs),
				Source: hubRepo, Scope: "供应商目录列出的示例模型，具体范围以模型文档为准。"})
		}
	}
	result.order()
	result.meta.Models = len(result.models)
	result.meta.Providers = len(result.providers)
	for _, item := range result.providers {
		p := item.Provider
		result.meta.Options = append(result.meta.Options, option{ID: p.ID, Name: p.Name})
		if p.Tier == "recurring" || p.Tier == "always" {
			result.meta.Recurring++
		}
	}
	return result, nil
}

func replacedGemini(id, name string) bool {
	// 两个旧模型已在 Google 定价页面公布替换路由，自 2026-12-01 生效。
	return id == "google-gemini" && (name == "gemini-2.5-pro" || name == "gemini-2.5-flash")
}

func commercialStatus(value json.RawMessage) string {
	switch string(value) {
	case "true":
		return "allowed"
	case "false":
		return "restricted"
	case `"conditional"`:
		return "conditional"
	default:
		return ""
	}
}

func readJSON(files fs.FS, path string, dest any) error {
	data, err := fs.ReadFile(files, path)
	if err == nil {
		err = json.Unmarshal(data, dest)
	}
	if err != nil {
		return fmt.Errorf("读取 %s：%w", path, err)
	}
	return nil
}

func numericQuotas(p hubProvider) []quota {
	var limits []quota
	for _, item := range []struct {
		label string
		value int
	}{
		{"RPM", p.Limits.RPM}, {"RPD", p.Limits.RPD}, {"每秒请求", p.Limits.RPS},
		{"每月请求", p.Limits.RequestsMonth}, {"TPD", p.Limits.TPD}, {"每月 Token", p.Limits.TokensMonth},
	} {
		if item.value > 0 {
			limits = append(limits, quota{item.label, strconv.Itoa(item.value)})
		}
	}
	return limits
}

func modelQuotas(id, rpm, tpm, rpd, tpd string) []quota {
	if id == "google-gemini" {
		return nil // Google 的公开文档将常用 Gemini 模型的实际限额放在 AI Studio 控制台中。
	}
	labels := []string{"RPM", "TPM", "RPD", "TPD"}
	values := []string{rpm, tpm, rpd, tpd}
	var result []quota
	for i, value := range values {
		if known(value) == "" || strings.Contains(value, "_tokens:") {
			continue
		}
		label := labels[i]
		if strings.Contains(strings.ToLower(value), "neurons") || strings.Contains(value, "credits") || strings.Contains(value, "grant") {
			label = "额度说明"
		}
		result = append(result, quota{label, value})
	}
	return result
}

func hubTier(kind string) string {
	switch kind {
	case "renewing-quota", "recurring-credit":
		return "recurring"
	case "perpetual":
		return "always"
	case "trial-credit":
		return "trial"
	default:
		return "unknown"
	}
}

func inferenceTier(kind string) string {
	switch kind {
	case "Rate-limited free":
		return "recurring"
	case "Trial credits", "Rate-limited free (Free Trial)":
		return "trial"
	case "Promo free (limited time)", "Rate-limited free (Experiment)":
		return "limited"
	default:
		return "unknown"
	}
}

func modelTier(cost, defaultTier, providerTier string) string {
	cost = strings.ToLower(cost)
	switch {
	case strings.Contains(cost, "trial"), strings.Contains(cost, "signup"), strings.Contains(cost, "lifetime credit"):
		return "trial"
	case strings.Contains(cost, "/mo model credits"):
		return "recurring"
	case defaultTier == "limited" || defaultTier == "trial":
		return defaultTier
	case providerTier == "always" || providerTier == "trial":
		return providerTier
	default:
		return defaultTier
	}
}

func modelModalities(kind string) []string {
	switch kind {
	case "chat":
		return []string{"text"}
	case "code", "reasoning":
		return []string{kind, "text"}
	case "stt", "tts":
		return []string{kind, "audio"}
	case "embedding":
		return []string{"embeddings"}
	case "":
		return nil
	default:
		return []string{kind}
	}
}

func known(value string) string {
	value = strings.TrimSpace(value)
	switch strings.ToLower(value) {
	case "", "unknown", "not published", "not specified", "unspecified", "n/a", "-", "—":
		return ""
	default:
		return value
	}
}

func first(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func slug(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9') && r < 128
	}), "-")
}

func has(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

func (c *catalog) order() {
	priorities := make(map[string]int)
	for i, id := range featured {
		priorities[id] = len(featured) - i
	}
	positions := make(map[*model]int)
	counts := make(map[string]int)
	for _, row := range c.models {
		positions[row.Model] = counts[row.Provider.ID]
		counts[row.Provider.ID]++
	}
	for _, rows := range [][]entry{c.providers, c.models} {
		sort.SliceStable(rows, func(i, j int) bool {
			a, b := rows[i], rows[j]
			priorityA, priorityB := priorities[a.Provider.ID], priorities[b.Provider.ID]
			if a.Model != nil {
				if (priorityA > 0) != (priorityB > 0) {
					return priorityA > 0
				}
				if priorityA > 0 && positions[a.Model] != positions[b.Model] {
					return positions[a.Model] < positions[b.Model]
				}
			}
			if priorityA != priorityB {
				return priorityA > priorityB
			}
			return strings.ToLower(a.Provider.Name) < strings.ToLower(b.Provider.Name)
		})
	}
}

func (c catalog) search(values url.Values) searchResult {
	rows := c.models
	if values.Get("view") == "providers" {
		rows = c.providers
	}
	query := strings.Fields(strings.ToLower(values.Get("q")))
	tier, modality, providerID := values.Get("tier"), values.Get("modality"), values.Get("provider")
	if values.Get("view") == "providers" {
		providerID = ""
	}
	noCard := values.Get("nocard") == "1"
	matches := make([]entry, 0)
	for _, row := range rows {
		p := row.Provider
		if providerID != "" && providerID != p.ID || noCard && (p.Card == nil || *p.Card) {
			continue
		}
		rowTier, modalities := p.Tier, p.Modalities
		fields := []string{p.Name, p.Aliases, p.ID}
		if row.Model != nil {
			rowTier, modalities = row.Model.Tier, row.Model.Modalities
			fields = append(fields, row.Model.Name)
		}
		if tier != "" && tier != rowTier || modality != "" && !has(modalities, modality) {
			continue
		}
		for _, kind := range modalities {
			fields = append(fields, kind, modalityNames[kind])
		}
		if containsTerms(fields, query) {
			matches = append(matches, row)
		}
	}
	const pageSize = 12
	pages := max(1, (len(matches)+pageSize-1)/pageSize)
	page, _ := strconv.Atoi(values.Get("page"))
	page = max(1, min(page, pages))
	start := (page - 1) * pageSize
	return searchResult{Meta: c.meta, Items: matches[start:min(start+pageSize, len(matches))], Total: len(matches), Page: page, Pages: pages}
}

func containsTerms(fields, terms []string) bool {
	text := strings.ToLower(strings.Join(fields, " "))
	plain := strings.ReplaceAll(slug(text), "-", "")
	for _, term := range terms {
		folded := strings.ReplaceAll(slug(term), "-", "")
		if !strings.Contains(text, term) && (folded == "" || !strings.Contains(plain, folded)) {
			return false
		}
	}
	return true
}
