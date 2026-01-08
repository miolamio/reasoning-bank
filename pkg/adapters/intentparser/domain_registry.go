package intentparser

type DomainConfig struct {
	Name        string
	Description string
	IntentTypes []string
	KeyFields   []string
	SchemaRef   string
}

type DomainRegistry struct {
	Domains map[string]DomainConfig
}

func NewDomainRegistry() *DomainRegistry {
	return &DomainRegistry{Domains: map[string]DomainConfig{}}
}

func (r *DomainRegistry) Register(domain DomainConfig) {
	if r.Domains == nil {
		r.Domains = map[string]DomainConfig{}
	}
	r.Domains[domain.Name] = domain
}

func (r *DomainRegistry) Get(name string) (DomainConfig, bool) {
	if r.Domains == nil {
		return DomainConfig{}, false
	}
	d, ok := r.Domains[name]
	return d, ok
}

func DefaultDomainRegistry() *DomainRegistry {
	reg := NewDomainRegistry()
	reg.Register(DomainConfig{
		Name:        "policy",
		Description: "Firewall/traffic policy rules",
		IntentTypes: []string{"policy_create", "policy_update", "policy_delete", "policy_list"},
		KeyFields:   []string{"APPLICATION", "SUB_PROTOCOL", "SRC_IP", "DST_IP", "action"},
		SchemaRef:   "PolicyRuleSchema",
	})
	reg.Register(DomainConfig{
		Name:        "clickhouse",
		Description: "Analytics queries to ClickHouse",
		IntentTypes: []string{"analytics_query", "top_n_query", "aggregation_query", "time_series_query"},
		KeyFields:   []string{"metrics", "dimensions", "filters", "time_range", "group_by"},
		SchemaRef:   "ClickHouseQuerySchema",
	})
	reg.Register(DomainConfig{
		Name:        "prometheus",
		Description: "Monitoring metrics queries",
		IntentTypes: []string{"metric_query", "alert_check"},
		KeyFields:   []string{"metric_name", "labels", "range", "step"},
		SchemaRef:   "PromQuerySchema",
	})
	reg.Register(DomainConfig{
		Name:        "meta",
		Description: "Cross-domain parsing strategies",
		IntentTypes: []string{"clarification", "multi_step", "follow_up"},
		KeyFields:   []string{"dependencies", "disambiguation", "context_refs"},
		SchemaRef:   "MetaSchema",
	})
	reg.Register(DomainConfig{
		Name:        "combined",
		Description: "Multi-domain requests",
		IntentTypes: []string{"combined_query"},
		KeyFields:   []string{"sub_queries", "execution_order", "dependencies"},
		SchemaRef:   "CombinedQuerySchema",
	})
	return reg
}
