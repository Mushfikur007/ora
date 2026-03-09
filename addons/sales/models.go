package sales

import "time"

// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
//  CUSTOMER MASTER DATA
//  Surpasses SAP KNA1/KNB1/KNVV — covers general, company-code, and sales-area data.
// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

// Customer is the full customer master record.
type Customer struct {
	// ── Identity ────────────────────────────────────────────────
	ID                string `json:"id"`
	ExternalID        string `json:"external_id"`        // Customer number in legacy/external systems
	AccountGroup      string `json:"account_group"`      // e.g. "SOLD" (sold-to), "SHIP" (ship-to), "BILL" (bill-to), "PAYP" (payer)
	CustomerType      string `json:"customer_type"`      // individual, company, government, non_profit
	Status            string `json:"status"`             // active, inactive, blocked, prospect, archived
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	CreatedBy         string `json:"created_by"`
	UpdatedBy         string `json:"updated_by"`

	// ── General Data (SAP KNA1 equivalent) ──────────────────────
	Name1             string `json:"name1"`              // Company name / Full name
	Name2             string `json:"name2"`              // Additional name
	Name3             string `json:"name3"`              // Supplementary name 1
	Name4             string `json:"name4"`              // Supplementary name 2
	LegalName         string `json:"legal_name"`         // Legal registered name
	TradingName       string `json:"trading_name"`       // Trading / DBA name
	Title             string `json:"title"`              // Mr. / Mrs. / Dr. / Prof.
	FirstName         string `json:"first_name"`         // For individual customers
	MiddleName        string `json:"middle_name"`
	LastName          string `json:"last_name"`
	Suffix            string `json:"suffix"`             // Jr. / Sr. / III
	Salutation        string `json:"salutation"`         // Dear Mr. Smith
	SearchTerm1       string `json:"search_term_1"`      // Sort/search key
	SearchTerm2       string `json:"search_term_2"`
	IndustryCode      string `json:"industry_code"`      // NAICS/SIC code
	IndustrySector    string `json:"industry_sector"`    // e.g. "manufacturing", "retail"
	IndustrySubSector string `json:"industry_sub_sector"`
	CompanySize       string `json:"company_size"`       // small, medium, large, enterprise
	AnnualRevenue     float64 `json:"annual_revenue"`    // USD
	EmployeeCount     int    `json:"employee_count"`
	FoundedYear       int    `json:"founded_year"`
	WebsiteURL        string `json:"website_url"`
	DUNSNumber        string `json:"duns_number"`        // Dun & Bradstreet D-U-N-S
	LEICode           string `json:"lei_code"`           // Legal Entity Identifier (ISO 17442)
	GLN               string `json:"gln"`                // Global Location Number (GS1)

	// ── Communication ───────────────────────────────────────────
	Phone             string `json:"phone"`
	Phone2            string `json:"phone_2"`
	Mobile            string `json:"mobile"`
	Fax               string `json:"fax"`
	Email             string `json:"email"`
	Email2            string `json:"email_2"`
	PreferredContact  string `json:"preferred_contact_method"` // email, phone, mail, portal
	Language          string `json:"language"`                 // ISO 639-1 code
	CommunicationLang string `json:"communication_language"`  // Language for documents

	// ── Addresses ───────────────────────────────────────────────
	MainAddress       Address   `json:"main_address"`
	ShippingAddresses []Address `json:"shipping_addresses"`
	BillingAddresses  []Address `json:"billing_addresses"`

	// ── Tax Information ─────────────────────────────────────────
	TaxNumber1        string `json:"tax_number_1"`       // Federal Tax ID / EIN
	TaxNumber2        string `json:"tax_number_2"`       // State Tax ID
	TaxNumber3        string `json:"tax_number_3"`       // VAT registration
	TaxNumber4        string `json:"tax_number_4"`       // GST registration
	TaxNumber5        string `json:"tax_number_5"`       // Additional tax ID
	VATRegistration   string `json:"vat_registration"`   // EU VAT ID
	TaxClassification string `json:"tax_classification"` // taxable, exempt, zero_rated
	TaxExemptionCert  string `json:"tax_exemption_cert"` // Certificate number
	TaxExemptionExpiry time.Time `json:"tax_exemption_expiry"`
	TaxJurisdiction   string `json:"tax_jurisdiction"`   // Tax jurisdiction code
	WithholdingTaxCode string `json:"withholding_tax_code"`
	WithholdingTaxRate float64 `json:"withholding_tax_rate"`
	FiscalAddress      string `json:"fiscal_address"`     // Registered address for tax

	// ── Financial / Company Code Data (SAP KNB1 equivalent) ─────
	CompanyCode        string `json:"company_code"`
	ReconciliationAcct string `json:"reconciliation_account"` // GL account
	PaymentTermsCode   string `json:"payment_terms_code"`     // e.g. "NET30", "2/10NET30"
	PaymentMethod      string `json:"payment_method"`         // wire, ach, check, credit_card
	PaymentMethodList  []string `json:"payment_method_list"`
	DunningProcedure   string `json:"dunning_procedure"`
	DunningLevel       int    `json:"dunning_level"`
	DunningBlock       bool   `json:"dunning_block"`
	CashManagementGroup string `json:"cash_management_group"`
	HouseBank          string `json:"house_bank"`
	BankKey            string `json:"bank_key"`
	BankAccount        string `json:"bank_account"`
	IBAN               string `json:"iban"`
	SWIFT              string `json:"swift"`
	ClearingWithVendor  bool   `json:"clearing_with_vendor"` // If also a vendor
	VendorID           string `json:"vendor_id"`             // Linked vendor account
	SortKey            string `json:"sort_key"`              // Allocation assignment number

	// ── Credit Management ───────────────────────────────────────
	CreditLimit        float64 `json:"credit_limit"`
	CreditExposure     float64 `json:"credit_exposure"`
	CreditAvailable    float64 `json:"credit_available"`
	CreditRating       string  `json:"credit_rating"`       // AAA, AA, A, BBB, etc.
	CreditScore        int     `json:"credit_score"`        // Numeric score (0-1000)
	CreditAgency       string  `json:"credit_agency"`       // D&B, Experian, etc.
	CreditRiskCategory string  `json:"credit_risk_category"` // low, medium, high, critical
	CreditCheckRule    string  `json:"credit_check_rule"`
	CreditBlocked      bool   `json:"credit_blocked"`
	CreditBlockReason  string `json:"credit_block_reason"`
	CreditReviewDate   time.Time `json:"credit_review_date"`
	LastCreditCheck    time.Time `json:"last_credit_check"`
	PaymentHistoryScore float64 `json:"payment_history_score"` // 0-100 internal score
	AvgDaysToPay       float64 `json:"avg_days_to_pay"`
	OverdueAmount      float64 `json:"overdue_amount"`
	TotalReceivables   float64 `json:"total_receivables"`
	InsuranceCoverage  float64 `json:"insurance_coverage"`
	InsuranceProvider  string  `json:"insurance_provider"`
	InsurancePolicy    string  `json:"insurance_policy"`

	// ── Sales Area Data (SAP KNVV equivalent) ───────────────────
	SalesOrg           string `json:"sales_org"`
	DistributionChannel string `json:"distribution_channel"`
	Division           string `json:"division"`
	SalesDistrict      string `json:"sales_district"`
	SalesRegion        string `json:"sales_region"`
	SalesOffice        string `json:"sales_office"`
	SalesGroup         string `json:"sales_group"`
	CustomerGroup      string `json:"customer_group"`       // e.g. "01" = major accounts
	CustomerGroup2     string `json:"customer_group_2"`
	CustomerGroup3     string `json:"customer_group_3"`
	CustomerGroup4     string `json:"customer_group_4"`
	CustomerGroup5     string `json:"customer_group_5"`
	PriceGroup         string `json:"price_group"`          // Price list group
	PriceList          string `json:"price_list"`
	Currency           string `json:"currency"`             // ISO 4217
	OrderProbability   int    `json:"order_probability"`    // % probability for pipeline
	ShippingCondition  string `json:"shipping_condition"`
	DeliveryPriority   int    `json:"delivery_priority"`    // 1 (highest) to 9
	DeliveryPlant      string `json:"delivery_plant"`
	IncotermsCode      string `json:"incoterms_code"`      // EXW, FOB, CIF, DDP, etc.
	IncotermsLocation  string `json:"incoterms_location"`
	IncotermsVersion   string `json:"incoterms_version"`   // 2020, 2010
	PartialDelivery    string `json:"partial_delivery"`     // allowed, not_allowed, per_agreement
	OrderCombination   bool   `json:"order_combination"`
	MaxPartialDeliveries int  `json:"max_partial_deliveries"`
	UnderdeliveryTol   float64 `json:"underdelivery_tolerance"` // %
	OverdeliveryTol    float64 `json:"overdelivery_tolerance"`  // %
	CompleteDelivery   bool    `json:"complete_delivery"`      // All-or-nothing delivery
	ItemProposal       string `json:"item_proposal"`          // Product proposal for customer
	ProductHierarchy   string `json:"product_hierarchy"`
	ABCClassification  string `json:"abc_classification"`     // A, B, C based on revenue
	AccountAssignmentGroup string `json:"account_assignment_group"`  // Revenue account
	TaxClassificationSales string `json:"tax_classification_sales"` // 0=exempt, 1=taxable
	OutputTaxClassification string `json:"output_tax_classification"`
	StatisticsGroup    string `json:"statistics_group"`

	// ── Partner Functions ───────────────────────────────────────
	Partners           []PartnerFunction `json:"partners"`

	// ── Contacts ────────────────────────────────────────────────
	Contacts           []Contact `json:"contacts"`

	// ── Bank Accounts ───────────────────────────────────────────
	BankAccounts       []BankAccount `json:"bank_accounts"`

	// ── Compliance ──────────────────────────────────────────────
	SanctionsChecked   bool      `json:"sanctions_checked"`
	SanctionsCheckDate time.Time `json:"sanctions_check_date"`
	SanctionsStatus    string    `json:"sanctions_status"`    // clear, flagged, blocked
	KYCStatus          string    `json:"kyc_status"`          // pending, verified, rejected
	KYCVerifiedDate    time.Time `json:"kyc_verified_date"`
	PEPStatus          string    `json:"pep_status"`          // Politically Exposed Person
	AMLRiskLevel       string    `json:"aml_risk_level"`      // low, medium, high
	EARClassification  string    `json:"ear_classification"`  // Export Admin. Regulations
	ExportLicenseReqd  bool      `json:"export_license_required"`
	CountryOfOrigin    string    `json:"country_of_origin"`
	Embargoed          bool      `json:"embargoed"`

	// ── Notes & Custom Fields ───────────────────────────────────
	Notes              string            `json:"notes"`
	InternalNotes      string            `json:"internal_notes"`
	Tags               []string          `json:"tags"`
	CustomFields       map[string]string `json:"custom_fields"`
	Attachments        []Attachment      `json:"attachments"`

	// ── Multi-tenancy ───────────────────────────────────────────
	TenantID           string `json:"tenant_id"`
}

// Address represents a standardized postal address.
type Address struct {
	ID              string `json:"id"`
	Label           string `json:"label"`           // "Main", "Warehouse 1", etc.
	AddressType     string `json:"address_type"`    // main, shipping, billing, legal, plant
	Street1         string `json:"street_1"`
	Street2         string `json:"street_2"`
	Street3         string `json:"street_3"`
	HouseNumber     string `json:"house_number"`
	Building        string `json:"building"`
	Floor           string `json:"floor"`
	Room            string `json:"room"`
	POBox           string `json:"po_box"`
	POBoxPostalCode string `json:"po_box_postal_code"`
	City            string `json:"city"`
	District        string `json:"district"`
	County          string `json:"county"`
	State           string `json:"state"`
	StateCode       string `json:"state_code"`
	PostalCode      string `json:"postal_code"`
	Country         string `json:"country"`        // ISO 3166-1 alpha-2
	CountryCode     string `json:"country_code"`   // ISO 3166-1 alpha-3
	Region          string `json:"region"`         // Geographic region
	TimeZone        string `json:"time_zone"`      // IANA time zone
	Latitude        float64 `json:"latitude"`
	Longitude       float64 `json:"longitude"`
	GeoAccuracy     string `json:"geo_accuracy"`   // rooftop, range, approximate
	Validated       bool   `json:"validated"`       // Address validation status
	ValidatedAt     time.Time `json:"validated_at"`
	IsDefault       bool   `json:"is_default"`
}

// PartnerFunction maps a customer role in the sales process (SAP partner functions).
type PartnerFunction struct {
	PartnerFunction string `json:"partner_function"` // SP (sold-to), SH (ship-to), BP (bill-to), PY (payer), CR (carrier), FW (freight), AG (agent)
	PartnerID       string `json:"partner_id"`
	PartnerName     string `json:"partner_name"`
	IsDefault       bool   `json:"is_default"`
	ValidFrom       time.Time `json:"valid_from"`
	ValidTo         time.Time `json:"valid_to"`
}

// Contact represents a person at the customer organization.
type Contact struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name"`
	Department      string `json:"department"`
	Function        string `json:"function"`        // purchasing, accounting, logistics, executive
	Phone           string `json:"phone"`
	Mobile          string `json:"mobile"`
	Email           string `json:"email"`
	PreferredLang   string `json:"preferred_language"`
	IsPrimary       bool   `json:"is_primary"`
	IsAuthorized    bool   `json:"is_authorized"`   // Authorized to place orders
	Notes           string `json:"notes"`
}

// BankAccount stores customer banking details.
type BankAccount struct {
	ID              string `json:"id"`
	BankCountry     string `json:"bank_country"`
	BankKey         string `json:"bank_key"`
	BankName        string `json:"bank_name"`
	BranchName      string `json:"branch_name"`
	AccountNumber   string `json:"account_number"`
	AccountHolder   string `json:"account_holder"`
	IBAN            string `json:"iban"`
	SWIFT           string `json:"swift"`
	RoutingNumber   string `json:"routing_number"`
	AccountType     string `json:"account_type"`     // checking, savings
	Currency        string `json:"currency"`
	IsDefault       bool   `json:"is_default"`
}

// Attachment is a file reference.
type Attachment struct {
	ID          string    `json:"id"`
	FileName    string    `json:"file_name"`
	FileSize    int64     `json:"file_size"`
	MimeType    string    `json:"mime_type"`
	StoragePath string    `json:"storage_path"`
	UploadedBy  string    `json:"uploaded_by"`
	UploadedAt  time.Time `json:"uploaded_at"`
	Category    string    `json:"category"` // contract, certificate, photo, document
}

// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
//  QUOTATION
//  Surpasses SAP VBAK/VBAP for quotation documents.
// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

// Quotation is a formal price offer to a customer (SAP document type QT).
type Quotation struct {
	ID                  string    `json:"id"`
	QuotationNumber     string    `json:"quotation_number"`
	ExternalRef         string    `json:"external_ref"`          // Customer's RFQ number
	Status              string    `json:"status"`                // draft, sent, accepted, rejected, expired, converted
	Version             int       `json:"version"`               // Revision tracking
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
	CreatedBy           string    `json:"created_by"`
	UpdatedBy           string    `json:"updated_by"`

	// ── Organizational ──────────────────────────────────────────
	SalesOrg            string `json:"sales_org"`
	DistributionChannel string `json:"distribution_channel"`
	Division            string `json:"division"`
	SalesOffice         string `json:"sales_office"`
	SalesGroup          string `json:"sales_group"`

	// ── Partners ────────────────────────────────────────────────
	SoldToPartyID       string `json:"sold_to_party_id"`
	SoldToPartyName     string `json:"sold_to_party_name"`
	ShipToPartyID       string `json:"ship_to_party_id"`
	ShipToPartyName     string `json:"ship_to_party_name"`
	BillToPartyID       string `json:"bill_to_party_id"`
	PayerID             string `json:"payer_id"`
	ContactPersonID     string `json:"contact_person_id"`
	SalesRepID          string `json:"sales_rep_id"`
	SalesRepName        string `json:"sales_rep_name"`
	SalesTeam           []string `json:"sales_team"`

	// ── Dates ───────────────────────────────────────────────────
	QuotationDate       time.Time `json:"quotation_date"`
	ValidFrom           time.Time `json:"valid_from"`
	ValidTo             time.Time `json:"valid_to"`
	BindingPeriodDays   int       `json:"binding_period_days"`
	RequestedDeliveryDate time.Time `json:"requested_delivery_date"`
	ExpectedCloseDate   time.Time `json:"expected_close_date"`

	// ── Commercial Terms ────────────────────────────────────────
	Currency            string  `json:"currency"`
	ExchangeRate        float64 `json:"exchange_rate"`
	ExchangeRateDate    time.Time `json:"exchange_rate_date"`
	PaymentTermsCode    string  `json:"payment_terms_code"`
	PaymentTermsDesc    string  `json:"payment_terms_description"`
	IncotermsCode       string  `json:"incoterms_code"`
	IncotermsLocation   string  `json:"incoterms_location"`
	IncotermsVersion    string  `json:"incoterms_version"`
	PriceList           string  `json:"price_list"`
	CustomerPriceGroup  string  `json:"customer_price_group"`
	PricingDate         time.Time `json:"pricing_date"`
	OrderProbability    int     `json:"order_probability"`      // % (for pipeline)
	DealStage           string  `json:"deal_stage"`             // qualifying, proposal, negotiation, closed_won, closed_lost

	// ── Shipping ────────────────────────────────────────────────
	ShippingCondition   string `json:"shipping_condition"`
	ShippingType        string `json:"shipping_type"`
	DeliveryPlant       string `json:"delivery_plant"`
	ShippingPoint       string `json:"shipping_point"`
	Route               string `json:"route"`
	CarrierID           string `json:"carrier_id"`
	FreightGroup        string `json:"freight_group"`

	// ── Documents ───────────────────────────────────────────────
	PrecedingDocType    string `json:"preceding_doc_type"`
	PrecedingDocNumber  string `json:"preceding_doc_number"`
	FollowOnDocuments   []DocumentFlowEntry `json:"follow_on_documents"`

	// ── Totals ──────────────────────────────────────────────────
	SubTotal            float64 `json:"sub_total"`
	DiscountTotal       float64 `json:"discount_total"`
	FreightTotal        float64 `json:"freight_total"`
	SurchargeTotal      float64 `json:"surcharge_total"`
	TaxTotal            float64 `json:"tax_total"`
	GrandTotal          float64 `json:"grand_total"`
	Margin              float64 `json:"margin"`
	MarginPercent       float64 `json:"margin_percent"`
	WeightGross         float64 `json:"weight_gross"`
	WeightNet           float64 `json:"weight_net"`
	WeightUnit          string  `json:"weight_unit"`
	VolumeTotal         float64 `json:"volume_total"`
	VolumeUnit          string  `json:"volume_unit"`

	// ── Items ───────────────────────────────────────────────────
	Items               []QuotationItem `json:"items"`
	HeaderConditions    []PricingConditionRecord `json:"header_conditions"`

	// ── Approval ────────────────────────────────────────────────
	RequiresApproval    bool      `json:"requires_approval"`
	ApprovalStatus      string    `json:"approval_status"`     // pending, approved, rejected
	ApprovalWorkflowID  string    `json:"approval_workflow_id"`
	ApprovedBy          string    `json:"approved_by"`
	ApprovedAt          time.Time `json:"approved_at"`
	ApprovalNotes       string    `json:"approval_notes"`

	// ── Notes ───────────────────────────────────────────────────
	HeaderText          string            `json:"header_text"`
	InternalNotes       string            `json:"internal_notes"`
	TermsAndConditions  string            `json:"terms_and_conditions"`
	CustomFields        map[string]string `json:"custom_fields"`
	Tags                []string          `json:"tags"`
	Attachments         []Attachment      `json:"attachments"`

	TenantID            string `json:"tenant_id"`
}

// QuotationItem is a line item on a quotation.
type QuotationItem struct {
	ItemNumber          int     `json:"item_number"`           // 10, 20, 30...
	ItemCategory        string  `json:"item_category"`         // TAN (standard), TANN (service), TAX, text
	HigherLevelItem     int     `json:"higher_level_item"`     // BOM parent
	ProductID           string  `json:"product_id"`
	ProductNumber       string  `json:"product_number"`
	ProductDescription  string  `json:"product_description"`
	CustomerMaterialNum string  `json:"customer_material_number"` // Customer's part number
	MaterialGroup       string  `json:"material_group"`
	ProductHierarchy    string  `json:"product_hierarchy"`
	Quantity            float64 `json:"quantity"`
	UnitOfMeasure       string  `json:"unit_of_measure"`
	AlternativeUoM      string  `json:"alternative_uom"`
	UoMConversionFactor float64 `json:"uom_conversion_factor"`
	DeliveryPlant       string  `json:"delivery_plant"`
	StorageLocation     string  `json:"storage_location"`
	BatchNumber         string  `json:"batch_number"`
	SerialNumberProfile string  `json:"serial_number_profile"`
	ShelfLife           int     `json:"shelf_life_days"`

	// Pricing
	NetPrice            float64 `json:"net_price"`
	PriceUnit           float64 `json:"price_unit"`           // Price per X units
	GrossPrice          float64 `json:"gross_price"`
	Discount            float64 `json:"discount"`
	DiscountPercent     float64 `json:"discount_percent"`
	NetValue            float64 `json:"net_value"`
	TaxAmount           float64 `json:"tax_amount"`
	TaxRate             float64 `json:"tax_rate"`
	TaxCode             string  `json:"tax_code"`
	CostPrice           float64 `json:"cost_price"`
	Margin              float64 `json:"margin"`
	MarginPercent       float64 `json:"margin_percent"`
	Conditions          []PricingConditionRecord `json:"conditions"`

	// Scheduling
	RequestedDeliveryDate time.Time `json:"requested_delivery_date"`
	ConfirmedDeliveryDate time.Time `json:"confirmed_delivery_date"`
	ATPCheckResult        string    `json:"atp_check_result"` // confirmed, partial, unavailable

	// Weight & Volume
	WeightGross         float64 `json:"weight_gross"`
	WeightNet           float64 `json:"weight_net"`
	WeightUnit          string  `json:"weight_unit"`
	Volume              float64 `json:"volume"`
	VolumeUnit          string  `json:"volume_unit"`

	// Configuration
	ConfigurableProduct bool              `json:"configurable_product"`
	ConfigValues        map[string]string `json:"config_values"`
	BOMExplosion        bool              `json:"bom_explosion"`

	// Texts
	ItemText            string `json:"item_text"`
	InternalNote        string `json:"internal_note"`

	// Rejection
	RejectionReason     string `json:"rejection_reason"`
	RejectionDate       time.Time `json:"rejection_date"`
}

// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
//  SALES ORDER
//  Surpasses SAP VBAK/VBAP/VBEP — covers header, items, schedule lines.
// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

// SalesOrder is the central commercial document (SAP document type OR/TA/RE).
type SalesOrder struct {
	ID                  string    `json:"id"`
	OrderNumber         string    `json:"order_number"`
	OrderType           string    `json:"order_type"`           // standard, rush, return, free, sample, consignment, credit_memo, debit_memo, scheduling_agreement, contract
	Status              string    `json:"status"`               // draft, confirmed, in_process, partially_delivered, delivered, invoiced, completed, cancelled, on_hold
	OverallDeliveryStatus string  `json:"overall_delivery_status"` // not_yet, partially, fully
	OverallBillingStatus string   `json:"overall_billing_status"`
	OverallBlockStatus  string    `json:"overall_block_status"` // none, credit, delivery, billing
	CreditCheckStatus   string    `json:"credit_check_status"`  // passed, failed, override
	RejectionStatus     string    `json:"rejection_status"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
	CreatedBy           string    `json:"created_by"`
	UpdatedBy           string    `json:"updated_by"`

	// ── Organizational (SAP sales area) ─────────────────────────
	SalesOrg            string `json:"sales_org"`
	DistributionChannel string `json:"distribution_channel"`
	Division            string `json:"division"`
	SalesOffice         string `json:"sales_office"`
	SalesGroup          string `json:"sales_group"`

	// ── Partners ────────────────────────────────────────────────
	SoldToPartyID       string `json:"sold_to_party_id"`
	SoldToPartyName     string `json:"sold_to_party_name"`
	ShipToPartyID       string `json:"ship_to_party_id"`
	ShipToPartyName     string `json:"ship_to_party_name"`
	BillToPartyID       string `json:"bill_to_party_id"`
	BillToPartyName     string `json:"bill_to_party_name"`
	PayerID             string `json:"payer_id"`
	PayerName           string `json:"payer_name"`
	CarrierID           string `json:"carrier_id"`
	ForwarderID         string `json:"forwarder_id"`
	BrokerID            string `json:"broker_id"`
	ContactPersonID     string `json:"contact_person_id"`
	SalesRepID          string `json:"sales_rep_id"`
	SalesRepName        string `json:"sales_rep_name"`
	SalesTeam           []string `json:"sales_team"`

	// ── Dates ───────────────────────────────────────────────────
	OrderDate           time.Time `json:"order_date"`
	RequestedDeliveryDate time.Time `json:"requested_delivery_date"`
	ConfirmedDeliveryDate time.Time `json:"confirmed_delivery_date"`
	PromisedDate        time.Time `json:"promised_date"`
	ScheduledShipDate   time.Time `json:"scheduled_ship_date"`
	PricingDate         time.Time `json:"pricing_date"`
	BillingDate         time.Time `json:"billing_date"`
	ContractStartDate   time.Time `json:"contract_start_date"`
	ContractEndDate     time.Time `json:"contract_end_date"`
	DeliveryBlockDate   time.Time `json:"delivery_block_date"`
	BillingBlockDate    time.Time `json:"billing_block_date"`

	// ── Commercial Terms ────────────────────────────────────────
	Currency            string  `json:"currency"`
	ExchangeRate        float64 `json:"exchange_rate"`
	ExchangeRateType    string  `json:"exchange_rate_type"`
	ExchangeRateDate    time.Time `json:"exchange_rate_date"`
	PaymentTermsCode    string  `json:"payment_terms_code"`
	PaymentTermsDesc    string  `json:"payment_terms_description"`
	PaymentGuarantee    string  `json:"payment_guarantee"`
	IncotermsCode       string  `json:"incoterms_code"`
	IncotermsLocation1  string  `json:"incoterms_location_1"`
	IncotermsLocation2  string  `json:"incoterms_location_2"`
	IncotermsVersion    string  `json:"incoterms_version"`
	PriceList           string  `json:"price_list"`
	CustomerPriceGroup  string  `json:"customer_price_group"`

	// ── Shipping ────────────────────────────────────────────────
	ShippingCondition   string `json:"shipping_condition"`
	ShippingType        string `json:"shipping_type"`           // ground, air, ocean, courier
	ShippingPoint       string `json:"shipping_point"`
	DeliveryPlant       string `json:"delivery_plant"`
	ReceivingPlant      string `json:"receiving_plant"`
	Route               string `json:"route"`
	TransportationZone  string `json:"transportation_zone"`
	LoadingGroup        string `json:"loading_group"`
	MeansOfTransport    string `json:"means_of_transport"`
	DeliveryPriority    int    `json:"delivery_priority"`
	PartialDelivery     string `json:"partial_delivery"`
	CompleteDelivery    bool   `json:"complete_delivery"`
	MaxPartialDeliveries int   `json:"max_partial_deliveries"`
	OrderCombination    bool   `json:"order_combination"`
	FreightGroup        string `json:"freight_group"`

	// ── Delivery / Billing Blocks ───────────────────────────────
	DeliveryBlock       string `json:"delivery_block"`
	DeliveryBlockReason string `json:"delivery_block_reason"`
	BillingBlock        string `json:"billing_block"`
	BillingBlockReason  string `json:"billing_block_reason"`
	CreditBlock         bool   `json:"credit_block"`
	CreditBlockReason   string `json:"credit_block_reason"`

	// ── Totals ──────────────────────────────────────────────────
	SubTotal            float64 `json:"sub_total"`
	DiscountTotal       float64 `json:"discount_total"`
	FreightTotal        float64 `json:"freight_total"`
	InsuranceTotal      float64 `json:"insurance_total"`
	SurchargeTotal      float64 `json:"surcharge_total"`
	TaxTotal            float64 `json:"tax_total"`
	WithholdingTaxTotal float64 `json:"withholding_tax_total"`
	GrandTotal          float64 `json:"grand_total"`
	AmountPaid          float64 `json:"amount_paid"`
	BalanceDue          float64 `json:"balance_due"`
	Margin              float64 `json:"margin"`
	MarginPercent       float64 `json:"margin_percent"`
	CostTotal           float64 `json:"cost_total"`
	ProfitCenter        string  `json:"profit_center"`
	CostCenter          string  `json:"cost_center"`
	WeightGross         float64 `json:"weight_gross"`
	WeightNet           float64 `json:"weight_net"`
	WeightUnit          string  `json:"weight_unit"`
	VolumeTotal         float64 `json:"volume_total"`
	VolumeUnit          string  `json:"volume_unit"`
	NumberOfPackages    int     `json:"number_of_packages"`

	// ── Document Flow ───────────────────────────────────────────
	PrecedingDocType    string `json:"preceding_doc_type"`   // QT (quotation), CT (contract)
	PrecedingDocNumber  string `json:"preceding_doc_number"`
	DocumentFlow        []DocumentFlowEntry `json:"document_flow"`

	// ── Items ───────────────────────────────────────────────────
	Items               []SalesOrderItem `json:"items"`
	HeaderConditions    []PricingConditionRecord `json:"header_conditions"`

	// ── Approval ────────────────────────────────────────────────
	RequiresApproval    bool      `json:"requires_approval"`
	ApprovalStatus      string    `json:"approval_status"`
	ApprovalChain       []ApprovalStep `json:"approval_chain"`

	// ── Output / Print ──────────────────────────────────────────
	OutputMedium        string    `json:"output_medium"`          // print, email, EDI, portal
	OutputStatus        string    `json:"output_status"`          // not_sent, sent, failed
	OutputSentAt        time.Time `json:"output_sent_at"`
	PrintedAt           time.Time `json:"printed_at"`
	EmailedAt           time.Time `json:"emailed_at"`

	// ── Texts ───────────────────────────────────────────────────
	HeaderText          string `json:"header_text"`
	ShippingInstructions string `json:"shipping_instructions"`
	PackingInstructions string `json:"packing_instructions"`
	InternalNotes       string `json:"internal_notes"`
	CustomerPO          string `json:"customer_po"`
	CustomerPODate      time.Time `json:"customer_po_date"`
	TermsAndConditions  string `json:"terms_and_conditions"`

	// ── Custom ──────────────────────────────────────────────────
	CustomFields        map[string]string `json:"custom_fields"`
	Tags                []string          `json:"tags"`
	Attachments         []Attachment      `json:"attachments"`

	// ── Audit ───────────────────────────────────────────────────
	ChangeHistory       []ChangeLogEntry `json:"change_history"`

	TenantID            string `json:"tenant_id"`
}

// SalesOrderItem is a line item on a sales order (SAP VBAP-level).
type SalesOrderItem struct {
	ItemNumber          int     `json:"item_number"`
	ItemCategory        string  `json:"item_category"`         // TAN, TANN, TAX, TATX, TAS (third party), TAB (BOM)
	HigherLevelItem     int     `json:"higher_level_item"`
	Status              string  `json:"status"`                // open, confirmed, delivered, invoiced, cancelled, rejected
	DeliveryStatus      string  `json:"delivery_status"`       // not_yet, partially, fully
	BillingStatus       string  `json:"billing_status"`        // not_yet, partially, fully
	RejectionReason     string  `json:"rejection_reason"`
	RejectionDate       time.Time `json:"rejection_date"`

	// ── Product ─────────────────────────────────────────────────
	ProductID           string  `json:"product_id"`
	ProductNumber       string  `json:"product_number"`
	ProductDescription  string  `json:"product_description"`
	CustomerMaterialNum string  `json:"customer_material_number"`
	MaterialGroup       string  `json:"material_group"`
	MaterialGroup2      string  `json:"material_group_2"`
	MaterialGroup3      string  `json:"material_group_3"`
	MaterialGroup4      string  `json:"material_group_4"`
	MaterialGroup5      string  `json:"material_group_5"`
	ProductHierarchy    string  `json:"product_hierarchy"`
	ProductType         string  `json:"product_type"`          // material, service, digital, subscription

	// ── Quantities ──────────────────────────────────────────────
	OrderQuantity       float64 `json:"order_quantity"`
	ConfirmedQuantity   float64 `json:"confirmed_quantity"`
	DeliveredQuantity   float64 `json:"delivered_quantity"`
	InvoicedQuantity    float64 `json:"invoiced_quantity"`
	ReturnedQuantity    float64 `json:"returned_quantity"`
	OpenQuantity        float64 `json:"open_quantity"`
	UnitOfMeasure       string  `json:"unit_of_measure"`
	SalesUoM            string  `json:"sales_uom"`
	BaseUoM             string  `json:"base_uom"`
	UoMConversionFactor float64 `json:"uom_conversion_factor"`
	UoMConversionDenom  float64 `json:"uom_conversion_denom"`

	// ── Plant / Storage ─────────────────────────────────────────
	DeliveryPlant       string `json:"delivery_plant"`
	StorageLocation     string `json:"storage_location"`
	ShippingPoint       string `json:"shipping_point"`
	LoadingGroup        string `json:"loading_group"`
	AvailabilityDate    time.Time `json:"availability_date"`
	GoodsIssueDate      time.Time `json:"goods_issue_date"`
	TransportationGroup string `json:"transportation_group"`
	Route               string `json:"route"`

	// ── Batch / Serial ──────────────────────────────────────────
	BatchNumber         string   `json:"batch_number"`
	BatchDetermination  bool     `json:"batch_determination"`
	SerialNumbers       []string `json:"serial_numbers"`
	SerialNumberProfile string   `json:"serial_number_profile"`
	ShelfLifeDays       int      `json:"shelf_life_days"`
	ExpirationDate      time.Time `json:"expiration_date"`

	// ── Pricing ─────────────────────────────────────────────────
	GrossPrice          float64 `json:"gross_price"`
	NetPrice            float64 `json:"net_price"`
	PriceUnit           float64 `json:"price_unit"`
	DiscountAmount      float64 `json:"discount_amount"`
	DiscountPercent     float64 `json:"discount_percent"`
	SurchargeAmount     float64 `json:"surcharge_amount"`
	FreightAmount       float64 `json:"freight_amount"`
	InsuranceAmount     float64 `json:"insurance_amount"`
	NetValue            float64 `json:"net_value"`
	TaxAmount           float64 `json:"tax_amount"`
	TaxRate             float64 `json:"tax_rate"`
	TaxCode             string  `json:"tax_code"`
	WithholdingTax      float64 `json:"withholding_tax"`
	CostPrice           float64 `json:"cost_price"`
	CostAmount          float64 `json:"cost_amount"`
	Margin              float64 `json:"margin"`
	MarginPercent       float64 `json:"margin_percent"`
	TransferPrice       float64 `json:"transfer_price"`
	StatisticalValue    float64 `json:"statistical_value"`
	Conditions          []PricingConditionRecord `json:"conditions"`

	// ── Schedule Lines (SAP VBEP equivalent) ────────────────────
	ScheduleLines       []ScheduleLine `json:"schedule_lines"`

	// ── Weight & Volume ─────────────────────────────────────────
	WeightGross         float64 `json:"weight_gross"`
	WeightNet           float64 `json:"weight_net"`
	WeightUnit          string  `json:"weight_unit"`
	Volume              float64 `json:"volume"`
	VolumeUnit          string  `json:"volume_unit"`
	DimensionLength     float64 `json:"dimension_length"`
	DimensionWidth      float64 `json:"dimension_width"`
	DimensionHeight     float64 `json:"dimension_height"`
	DimensionUnit       string  `json:"dimension_unit"`

	// ── Account Assignment ──────────────────────────────────────
	ProfitCenter        string `json:"profit_center"`
	CostCenter          string `json:"cost_center"`
	WBSElement          string `json:"wbs_element"`
	GLAccount           string `json:"gl_account"`
	BusinessArea        string `json:"business_area"`
	FunctionalArea      string `json:"functional_area"`
	AccountAssignmentCat string `json:"account_assignment_category"`
	RevenueAccount      string `json:"revenue_account"`
	COGSAccount         string `json:"cogs_account"`

	// ── Configuration ───────────────────────────────────────────
	ConfigurableProduct bool              `json:"configurable_product"`
	ConfigValues        map[string]string `json:"config_values"`
	BOMExplosion        bool              `json:"bom_explosion"`
	BOMComponents       []BOMComponent    `json:"bom_components"`

	// ── Compliance ──────────────────────────────────────────────
	ExportControlClass  string `json:"export_control_class"`
	HazmatClass         string `json:"hazmat_class"`
	HazmatDescription   string `json:"hazmat_description"`
	CountryOfOrigin     string `json:"country_of_origin"`
	CustomsTariffNumber string `json:"customs_tariff_number"` // HS Code
	PreferenceIndicator string `json:"preference_indicator"`

	// ── Texts ───────────────────────────────────────────────────
	ItemText            string `json:"item_text"`
	InternalNote        string `json:"internal_note"`
	PackingInstruction  string `json:"packing_instruction"`
}

// ScheduleLine represents delivery schedule lines within an order item (SAP VBEP).
type ScheduleLine struct {
	ScheduleLineNumber  int       `json:"schedule_line_number"`
	Category            string    `json:"category"`               // CP (MRP), CN (no MRP), BN (GR-based)
	DeliveryDate        time.Time `json:"delivery_date"`
	OrderQuantity       float64   `json:"order_quantity"`
	ConfirmedQuantity   float64   `json:"confirmed_quantity"`
	DeliveredQuantity   float64   `json:"delivered_quantity"`
	RoundingQuantity    float64   `json:"rounding_quantity"`
	ATPCheckDate        time.Time `json:"atp_check_date"`
	ATPCheckResult      string    `json:"atp_check_result"`       // confirmed, backorder
	MaterialAvailDate   time.Time `json:"material_avail_date"`
	GoodsIssueDate      time.Time `json:"goods_issue_date"`
	LoadingDate         time.Time `json:"loading_date"`
	TransportPlanDate   time.Time `json:"transport_plan_date"`
	IsFixed             bool      `json:"is_fixed"`
}

// BOMComponent represents a bill of materials component in the order item.
type BOMComponent struct {
	ComponentID       string  `json:"component_id"`
	ProductID         string  `json:"product_id"`
	ProductNumber     string  `json:"product_number"`
	Description       string  `json:"description"`
	Quantity          float64 `json:"quantity"`
	UnitOfMeasure     string  `json:"unit_of_measure"`
	ItemCategory      string  `json:"item_category"`
	SortString        string  `json:"sort_string"`
	IsPhantom         bool    `json:"is_phantom"`
}

// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
//  PRICING CONDITIONS
//  Surpasses SAP condition technique (KONV/KONH/KONP).
// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

// PricingConditionRecord represents a pricing condition (SAP KONP).
type PricingConditionRecord struct {
	ID                string    `json:"id"`
	StepNumber        int       `json:"step_number"`       // Processing sequence
	ConditionType     string    `json:"condition_type"`    // PR00 (price), K004 (material discount), K007 (customer discount), KF00 (freight), MWST (tax)
	ConditionTypeDesc string    `json:"condition_type_description"`
	Category          string    `json:"category"`          // price, discount, surcharge, freight, tax, cost, inter_company
	CalculationType   string    `json:"calculation_type"`  // fixed_amount, percentage, quantity, weight, volume, formula
	ConditionBase     string    `json:"condition_base"`    // What it applies to: gross, net_price, quantity, weight
	AccessSequence    string    `json:"access_sequence"`   // Lookup hierarchy

	// Values
	ConditionRate     float64 `json:"condition_rate"`     // Rate or percentage
	ConditionValue    float64 `json:"condition_value"`    // Calculated value
	ConditionCurrency string  `json:"condition_currency"`
	PricingUnit       float64 `json:"pricing_unit"`       // Per X units
	UnitOfMeasure     string  `json:"unit_of_measure"`
	BaseValue         float64 `json:"base_value"`         // Base for percentage calc
	ConditionAmount   float64 `json:"condition_amount"`   // Final amount

	// Scale Pricing
	IsScaleBased      bool              `json:"is_scale_based"`
	ScaleType         string            `json:"scale_type"`   // quantity, value, weight, volume
	ScaleBasis        string            `json:"scale_basis"`
	ScaleTiers        []PriceScaleTier  `json:"scale_tiers"`

	// Validity
	ValidFrom         time.Time `json:"valid_from"`
	ValidTo           time.Time `json:"valid_to"`

	// Keys (what this condition applies to)
	SalesOrg          string `json:"sales_org"`
	DistChannel       string `json:"distribution_channel"`
	Division          string `json:"division"`
	CustomerID        string `json:"customer_id"`
	CustomerGroup     string `json:"customer_group"`
	PriceGroup        string `json:"price_group"`
	PriceList         string `json:"price_list"`
	ProductID         string `json:"product_id"`
	MaterialGroup     string `json:"material_group"`
	ProductHierarchy  string `json:"product_hierarchy"`
	Country           string `json:"country"`
	Region            string `json:"region"`
	IncotermsCode     string `json:"incoterms_code"`

	// Control
	IsManual          bool   `json:"is_manual"`            // Manually entered
	IsStatistical     bool   `json:"is_statistical"`       // Information only, no pricing impact
	IsHeader          bool   `json:"is_header"`            // Header-level vs item-level
	IsActive          bool   `json:"is_active"`
	IsPrintRelevant   bool   `json:"is_print_relevant"`
	GroupCondition    bool   `json:"group_condition"`      // Applied to group totals
	ConditionExclusion string `json:"condition_exclusion"` // Exclusion group

	// Limits
	MaxAmount         float64 `json:"max_amount"`
	MinAmount         float64 `json:"min_amount"`
	MaxPercent        float64 `json:"max_percent"`

	// Traceability
	CreatedBy         string    `json:"created_by"`
	CreatedAt         time.Time `json:"created_at"`
	ChangedBy         string    `json:"changed_by"`
	ChangedAt         time.Time `json:"changed_at"`

	TenantID          string `json:"tenant_id"`
}

// PriceScaleTier defines tiered/scale pricing.
type PriceScaleTier struct {
	FromQuantity   float64 `json:"from_quantity"`
	ToQuantity     float64 `json:"to_quantity"`
	Rate           float64 `json:"rate"`
	Amount         float64 `json:"amount"`
	DiscountPct    float64 `json:"discount_percent"`
}

// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
//  DELIVERY / SHIPPING
//  Surpasses SAP LIKP/LIPS (delivery header/item).
// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

// Delivery represents an outbound delivery (SAP LIKP).
type Delivery struct {
	ID                  string    `json:"id"`
	DeliveryNumber      string    `json:"delivery_number"`
	DeliveryType        string    `json:"delivery_type"`       // LF (standard), LR (return), EL (inbound)
	Status              string    `json:"status"`              // created, picking, picked, packing, packed, goods_issued, shipped, delivered, pod_confirmed
	PickingStatus       string    `json:"picking_status"`      // not_started, in_progress, complete
	PackingStatus       string    `json:"packing_status"`      // not_packed, partially, fully
	GoodsIssueStatus    string    `json:"goods_issue_status"`  // not_posted, posted
	TransportationStatus string   `json:"transportation_status"` // not_planned, planned, in_transit, delivered
	PODStatus           string    `json:"pod_status"`          // not_confirmed, confirmed, rejected
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
	CreatedBy           string    `json:"created_by"`
	UpdatedBy           string    `json:"updated_by"`

	// ── Reference Documents ─────────────────────────────────────
	SalesOrderID        string `json:"sales_order_id"`
	SalesOrderNumber    string `json:"sales_order_number"`
	ShipmentID          string `json:"shipment_id"`
	TransportOrderID    string `json:"transport_order_id"`
	DocumentFlow        []DocumentFlowEntry `json:"document_flow"`

	// ── Partners ────────────────────────────────────────────────
	SoldToPartyID       string `json:"sold_to_party_id"`
	ShipToPartyID       string `json:"ship_to_party_id"`
	ShipToAddress       Address `json:"ship_to_address"`
	CarrierID           string `json:"carrier_id"`
	CarrierName         string `json:"carrier_name"`
	ForwarderID         string `json:"forwarder_id"`
	ForwarderName       string `json:"forwarder_name"`

	// ── Shipping ────────────────────────────────────────────────
	ShippingPoint       string    `json:"shipping_point"`
	LoadingPoint        string    `json:"loading_point"`
	StagingArea         string    `json:"staging_area"`
	Door                string    `json:"door"`
	ReceivingPoint      string    `json:"receiving_point"`
	ShippingCondition   string    `json:"shipping_condition"`
	ShippingType        string    `json:"shipping_type"`
	MeansOfTransport    string    `json:"means_of_transport"`
	MeansOfTransportID  string    `json:"means_of_transport_id"` // Vehicle / vessel
	Route               string    `json:"route"`
	TransportationZone  string    `json:"transportation_zone"`
	IncotermsCode       string    `json:"incoterms_code"`
	IncotermsLocation   string    `json:"incoterms_location"`
	SpecialProcessing   string    `json:"special_processing"`
	DeliveryPriority    int       `json:"delivery_priority"`

	// ── Dates ───────────────────────────────────────────────────
	PlannedGIDate       time.Time `json:"planned_goods_issue_date"`
	ActualGIDate        time.Time `json:"actual_goods_issue_date"`
	PickingDate         time.Time `json:"picking_date"`
	LoadingDate         time.Time `json:"loading_date"`
	TransportPlanDate   time.Time `json:"transport_plan_date"`
	DeliveryDate        time.Time `json:"delivery_date"`
	ActualDeliveryDate  time.Time `json:"actual_delivery_date"`
	PODDate             time.Time `json:"pod_date"`

	// ── Weight & Volume ─────────────────────────────────────────
	WeightGross         float64 `json:"weight_gross"`
	WeightNet           float64 `json:"weight_net"`
	WeightTare          float64 `json:"weight_tare"`
	WeightUnit          string  `json:"weight_unit"`
	VolumeTotal         float64 `json:"volume_total"`
	VolumeUnit          string  `json:"volume_unit"`
	NumberOfPackages    int     `json:"number_of_packages"`

	// ── Tracking ────────────────────────────────────────────────
	TrackingNumber      string `json:"tracking_number"`
	TrackingURL         string `json:"tracking_url"`
	BillOfLading        string `json:"bill_of_lading"`
	SealNumber          string `json:"seal_number"`
	ContainerNumber     string `json:"container_number"`
	ContainerType       string `json:"container_type"`
	VehiclePlate        string `json:"vehicle_plate"`
	DriverName          string `json:"driver_name"`
	DriverPhone         string `json:"driver_phone"`
	EstimatedArrival    time.Time `json:"estimated_arrival"`

	// ── Customs ──────────────────────────────────────────────────
	ExportDeclaration   string `json:"export_declaration"`
	CustomsStatus       string `json:"customs_status"`
	CustomsDocNumber    string `json:"customs_doc_number"`
	DangerousGoodsClass string `json:"dangerous_goods_class"`
	TemperatureControl  string `json:"temperature_control"`
	TemperatureMin      float64 `json:"temperature_min"`
	TemperatureMax      float64 `json:"temperature_max"`

	// ── Items ───────────────────────────────────────────────────
	Items               []DeliveryItem `json:"items"`
	HandlingUnits       []HandlingUnit `json:"handling_units"`

	// ── Notes ───────────────────────────────────────────────────
	ShippingInstructions string `json:"shipping_instructions"`
	PackingInstructions  string `json:"packing_instructions"`
	SpecialInstructions  string `json:"special_instructions"`
	InternalNotes        string `json:"internal_notes"`
	PODNotes             string `json:"pod_notes"`
	CustomFields         map[string]string `json:"custom_fields"`
	Attachments          []Attachment `json:"attachments"`

	TenantID            string `json:"tenant_id"`
}

// DeliveryItem is a line item within a delivery (SAP LIPS).
type DeliveryItem struct {
	ItemNumber          int     `json:"item_number"`
	SalesOrderItem      int     `json:"sales_order_item"`
	ProductID           string  `json:"product_id"`
	ProductNumber       string  `json:"product_number"`
	ProductDescription  string  `json:"product_description"`
	DeliveryQuantity    float64 `json:"delivery_quantity"`
	PickedQuantity      float64 `json:"picked_quantity"`
	PackedQuantity      float64 `json:"packed_quantity"`
	GoodsIssuedQuantity float64 `json:"goods_issued_quantity"`
	UnitOfMeasure       string  `json:"unit_of_measure"`
	DeliveryPlant       string  `json:"delivery_plant"`
	StorageLocation     string  `json:"storage_location"`
	StorageBin          string  `json:"storage_bin"`
	BatchNumber         string  `json:"batch_number"`
	SerialNumbers       []string `json:"serial_numbers"`
	HandlingUnitID      string  `json:"handling_unit_id"`
	WeightGross         float64 `json:"weight_gross"`
	WeightNet           float64 `json:"weight_net"`
	WeightUnit          string  `json:"weight_unit"`
	Volume              float64 `json:"volume"`
	VolumeUnit          string  `json:"volume_unit"`
	HazmatIndicator     bool    `json:"hazmat_indicator"`
	PickingStatus       string  `json:"picking_status"`
	GoodsMovementType   string  `json:"goods_movement_type"` // 601 (goods issue)
}

// HandlingUnit represents a packaging unit (pallet, box, etc.).
type HandlingUnit struct {
	ID                string  `json:"id"`
	HUType            string  `json:"hu_type"`           // pallet, box, crate, envelope
	PackagingMaterial string  `json:"packaging_material"`
	ExternalID        string  `json:"external_id"`       // SSCC barcode
	ParentHUID        string  `json:"parent_hu_id"`      // Nested HU
	WeightGross       float64 `json:"weight_gross"`
	WeightTare        float64 `json:"weight_tare"`
	WeightNet         float64 `json:"weight_net"`
	WeightUnit        string  `json:"weight_unit"`
	Volume            float64 `json:"volume"`
	VolumeUnit        string  `json:"volume_unit"`
	Length            float64 `json:"length"`
	Width             float64 `json:"width"`
	Height            float64 `json:"height"`
	DimensionUnit     string  `json:"dimension_unit"`
	Items             []int   `json:"item_numbers"`      // Delivery item numbers in this HU
	IsClosed          bool    `json:"is_closed"`
}

// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
//  BILLING / INVOICE
//  Surpasses SAP VBRK/VBRP (billing header/item).
// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

// Invoice represents a billing document (SAP VBRK).
type Invoice struct {
	ID                  string    `json:"id"`
	InvoiceNumber       string    `json:"invoice_number"`
	InvoiceType         string    `json:"invoice_type"`        // F2 (invoice), G2 (credit memo), L2 (debit memo), S1 (cancellation)
	Status              string    `json:"status"`              // draft, released, sent, partially_paid, paid, overdue, cancelled, written_off
	PaymentStatus       string    `json:"payment_status"`      // unpaid, partially_paid, paid, overpaid
	AccountingStatus    string    `json:"accounting_status"`   // not_posted, posted, cleared
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
	CreatedBy           string    `json:"created_by"`
	UpdatedBy           string    `json:"updated_by"`

	// ── Reference Documents ─────────────────────────────────────
	SalesOrderID        string `json:"sales_order_id"`
	SalesOrderNumber    string `json:"sales_order_number"`
	DeliveryID          string `json:"delivery_id"`
	DeliveryNumber      string `json:"delivery_number"`
	DocumentFlow        []DocumentFlowEntry `json:"document_flow"`

	// ── Partners ────────────────────────────────────────────────
	SoldToPartyID       string `json:"sold_to_party_id"`
	BillToPartyID       string `json:"bill_to_party_id"`
	BillToAddress       Address `json:"bill_to_address"`
	PayerID             string `json:"payer_id"`
	PayerName           string `json:"payer_name"`

	// ── Organizational ──────────────────────────────────────────
	SalesOrg            string `json:"sales_org"`
	DistributionChannel string `json:"distribution_channel"`
	Division            string `json:"division"`
	CompanyCode         string `json:"company_code"`

	// ── Dates ───────────────────────────────────────────────────
	InvoiceDate         time.Time `json:"invoice_date"`
	BillingDate         time.Time `json:"billing_date"`
	DueDate             time.Time `json:"due_date"`
	BaselineDate        time.Time `json:"baseline_date"`
	CashDiscountDate1   time.Time `json:"cash_discount_date_1"`
	CashDiscountDate2   time.Time `json:"cash_discount_date_2"`
	NetDueDate          time.Time `json:"net_due_date"`
	PaymentReceivedDate time.Time `json:"payment_received_date"`
	ClearingDate        time.Time `json:"clearing_date"`

	// ── Payment Terms ───────────────────────────────────────────
	PaymentTermsCode    string  `json:"payment_terms_code"`
	PaymentTermsDesc    string  `json:"payment_terms_description"`
	CashDiscount1Pct    float64 `json:"cash_discount_1_percent"`
	CashDiscount1Days   int     `json:"cash_discount_1_days"`
	CashDiscount2Pct    float64 `json:"cash_discount_2_percent"`
	CashDiscount2Days   int     `json:"cash_discount_2_days"`
	NetDays             int     `json:"net_days"`
	PaymentMethod       string  `json:"payment_method"`
	PaymentReference    string  `json:"payment_reference"`

	// ── Amounts ─────────────────────────────────────────────────
	Currency            string  `json:"currency"`
	ExchangeRate        float64 `json:"exchange_rate"`
	SubTotal            float64 `json:"sub_total"`
	DiscountTotal       float64 `json:"discount_total"`
	FreightTotal        float64 `json:"freight_total"`
	SurchargeTotal      float64 `json:"surcharge_total"`
	TaxTotal            float64 `json:"tax_total"`
	WithholdingTaxTotal float64 `json:"withholding_tax_total"`
	GrandTotal          float64 `json:"grand_total"`
	AmountPaid          float64 `json:"amount_paid"`
	BalanceDue          float64 `json:"balance_due"`
	CashDiscountTaken   float64 `json:"cash_discount_taken"`
	WriteOffAmount      float64 `json:"write_off_amount"`
	LocalCurrencyAmount float64 `json:"local_currency_amount"`

	// ── Accounting ──────────────────────────────────────────────
	FiscalYear          string `json:"fiscal_year"`
	FiscalPeriod        string `json:"fiscal_period"`
	AccountingDocNumber string `json:"accounting_doc_number"`
	ProfitCenter        string `json:"profit_center"`
	CostCenter          string `json:"cost_center"`
	RevenueAccount      string `json:"revenue_account"`
	ReceivablesAccount  string `json:"receivables_account"`
	TaxAccount          string `json:"tax_account"`

	// ── Revenue Recognition ─────────────────────────────────────
	RevenueRecognitionMethod string    `json:"revenue_recognition_method"` // delivery, invoice, payment, over_time
	RevenueRecognizedAt      time.Time `json:"revenue_recognized_at"`
	DeferredRevenueAmount    float64   `json:"deferred_revenue_amount"`

	// ── E-Invoicing ─────────────────────────────────────────────
	EInvoiceStatus      string `json:"e_invoice_status"`     // not_applicable, pending, submitted, accepted, rejected
	EInvoiceRef         string `json:"e_invoice_ref"`
	EInvoiceFormat      string `json:"e_invoice_format"`     // UBL, CII, Facturae, etc.
	DigitalSignature    string `json:"digital_signature"`

	// ── Dunning ─────────────────────────────────────────────────
	DunningLevel        int       `json:"dunning_level"`
	DunningDate         time.Time `json:"dunning_date"`
	DunningBlock        bool      `json:"dunning_block"`
	LastDunningDate     time.Time `json:"last_dunning_date"`

	// ── Items ───────────────────────────────────────────────────
	Items               []InvoiceItem `json:"items"`
	HeaderConditions    []PricingConditionRecord `json:"header_conditions"`
	TaxBreakdown        []TaxLine `json:"tax_breakdown"`

	// ── Output ──────────────────────────────────────────────────
	OutputMedium        string    `json:"output_medium"`
	OutputStatus        string    `json:"output_status"`
	SentAt              time.Time `json:"sent_at"`
	SentTo              string    `json:"sent_to"`
	SentMethod          string    `json:"sent_method"` // email, portal, EDI, print

	// ── Notes ───────────────────────────────────────────────────
	HeaderText          string            `json:"header_text"`
	FooterText          string            `json:"footer_text"`
	InternalNotes       string            `json:"internal_notes"`
	CustomFields        map[string]string `json:"custom_fields"`
	Attachments         []Attachment      `json:"attachments"`

	TenantID            string `json:"tenant_id"`
}

// InvoiceItem is a line item on an invoice (SAP VBRP).
type InvoiceItem struct {
	ItemNumber          int     `json:"item_number"`
	SalesOrderItem      int     `json:"sales_order_item"`
	DeliveryItem        int     `json:"delivery_item"`
	ProductID           string  `json:"product_id"`
	ProductNumber       string  `json:"product_number"`
	ProductDescription  string  `json:"product_description"`
	BillingQuantity     float64 `json:"billing_quantity"`
	UnitOfMeasure       string  `json:"unit_of_measure"`
	NetPrice            float64 `json:"net_price"`
	PriceUnit           float64 `json:"price_unit"`
	NetValue            float64 `json:"net_value"`
	TaxAmount           float64 `json:"tax_amount"`
	TaxRate             float64 `json:"tax_rate"`
	TaxCode             string  `json:"tax_code"`
	DiscountAmount      float64 `json:"discount_amount"`
	GrossValue          float64 `json:"gross_value"`
	CostPrice           float64 `json:"cost_price"`
	CostAmount          float64 `json:"cost_amount"`
	Margin              float64 `json:"margin"`
	MarginPercent       float64 `json:"margin_percent"`
	ProfitCenter        string  `json:"profit_center"`
	RevenueAccount      string  `json:"revenue_account"`
	COGSAccount         string  `json:"cogs_account"`
	Conditions          []PricingConditionRecord `json:"conditions"`
}

// TaxLine is a tax breakdown line.
type TaxLine struct {
	TaxCode        string  `json:"tax_code"`
	TaxDescription string  `json:"tax_description"`
	TaxRate        float64 `json:"tax_rate"`
	TaxableAmount  float64 `json:"taxable_amount"`
	TaxAmount      float64 `json:"tax_amount"`
	TaxJurisdiction string `json:"tax_jurisdiction"`
	TaxType        string  `json:"tax_type"` // output_tax, input_tax, withholding
}

// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
//  RETURNS & CREDIT MEMOS
//  Surpasses SAP returns processing (RE document type).
// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

// ReturnOrder represents a sales return / RMA.
type ReturnOrder struct {
	ID                  string    `json:"id"`
	ReturnNumber        string    `json:"return_number"`
	RMANumber           string    `json:"rma_number"`
	ReturnType          string    `json:"return_type"`        // standard, exchange, repair, warranty, recall
	Status              string    `json:"status"`             // requested, approved, rejected, received, inspected, credited, closed
	InspectionStatus    string    `json:"inspection_status"`  // pending, passed, failed
	RefundStatus        string    `json:"refund_status"`      // pending, partial, complete
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
	CreatedBy           string    `json:"created_by"`

	// References
	OriginalOrderID     string `json:"original_order_id"`
	OriginalOrderNumber string `json:"original_order_number"`
	OriginalInvoiceID   string `json:"original_invoice_id"`
	CreditMemoID        string `json:"credit_memo_id"`
	ReplacementOrderID  string `json:"replacement_order_id"`
	DocumentFlow        []DocumentFlowEntry `json:"document_flow"`

	// Partners
	CustomerID          string  `json:"customer_id"`
	CustomerName        string  `json:"customer_name"`
	ReturnAddress       Address `json:"return_address"`

	// Reason
	ReturnReasonCode    string `json:"return_reason_code"`
	ReturnReasonDesc    string `json:"return_reason_description"`
	ReturnReasonCategory string `json:"return_reason_category"` // defective, wrong_item, damaged, unwanted, warranty, recall
	CustomerComments    string `json:"customer_comments"`
	InternalNotes       string `json:"internal_notes"`
	QualityNotification string `json:"quality_notification"`

	// Return Shipping
	ReturnShippingMethod string    `json:"return_shipping_method"`
	ReturnLabel          bool      `json:"return_label_provided"`
	ReturnTrackingNumber string    `json:"return_tracking_number"`
	ReturnCarrier        string    `json:"return_carrier"`
	ShippedDate          time.Time `json:"shipped_date"`
	ReceivedDate         time.Time `json:"received_date"`
	InspectedDate        time.Time `json:"inspected_date"`
	InspectedBy          string    `json:"inspected_by"`
	InspectionNotes      string    `json:"inspection_notes"`

	// Financial
	Currency            string  `json:"currency"`
	RefundAmount        float64 `json:"refund_amount"`
	RestockingFee       float64 `json:"restocking_fee"`
	RestockingFeePercent float64 `json:"restocking_fee_percent"`
	ShippingRefund      float64 `json:"shipping_refund"`
	TaxRefund           float64 `json:"tax_refund"`
	NetRefundAmount     float64 `json:"net_refund_amount"`
	RefundMethod        string  `json:"refund_method"` // original_payment, store_credit, check, wire

	// Items
	Items               []ReturnItem `json:"items"`

	// Disposition
	DispositionAction   string `json:"disposition_action"` // restock, scrap, rework, donate, return_to_vendor

	// Approval
	RequiresApproval    bool      `json:"requires_approval"`
	ApprovalStatus      string    `json:"approval_status"`
	ApprovedBy          string    `json:"approved_by"`
	ApprovedAt          time.Time `json:"approved_at"`

	CustomFields        map[string]string `json:"custom_fields"`
	Attachments         []Attachment      `json:"attachments"`
	TenantID            string            `json:"tenant_id"`
}

// ReturnItem is a line item on a return order.
type ReturnItem struct {
	ItemNumber          int     `json:"item_number"`
	OriginalOrderItem   int     `json:"original_order_item"`
	ProductID           string  `json:"product_id"`
	ProductNumber       string  `json:"product_number"`
	ProductDescription  string  `json:"product_description"`
	ReturnQuantity      float64 `json:"return_quantity"`
	ReceivedQuantity    float64 `json:"received_quantity"`
	UsableQuantity      float64 `json:"usable_quantity"`
	DamagedQuantity     float64 `json:"damaged_quantity"`
	UnitOfMeasure       string  `json:"unit_of_measure"`
	ReturnReason        string  `json:"return_reason"`
	Condition           string  `json:"condition"`          // new, used, damaged, defective
	InspectionResult    string  `json:"inspection_result"`  // pass, fail, partial
	DispositionAction   string  `json:"disposition_action"`
	RefundUnitPrice     float64 `json:"refund_unit_price"`
	RefundAmount        float64 `json:"refund_amount"`
	RestockingFee       float64 `json:"restocking_fee"`
	SerialNumbers       []string `json:"serial_numbers"`
	BatchNumber         string  `json:"batch_number"`
	Photos              []string `json:"photos"`
	Notes               string  `json:"notes"`
}

// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
//  DOCUMENT FLOW (SAP VBFA equivalent)
// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

// DocumentFlowEntry traces the lifecycle: inquiry → quotation → order → delivery → invoice.
type DocumentFlowEntry struct {
	PrecedingDocType   string    `json:"preceding_doc_type"`
	PrecedingDocNumber string    `json:"preceding_doc_number"`
	PrecedingDocItem   int       `json:"preceding_doc_item"`
	SubsequentDocType  string    `json:"subsequent_doc_type"`
	SubsequentDocNum   string    `json:"subsequent_doc_number"`
	SubsequentDocItem  int       `json:"subsequent_doc_item"`
	Quantity           float64   `json:"quantity"`
	CreatedAt          time.Time `json:"created_at"`
}

// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
//  APPROVAL WORKFLOW
// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

// ApprovalStep is one step in a multi-level approval workflow.
type ApprovalStep struct {
	StepNumber   int       `json:"step_number"`
	ApproverID   string    `json:"approver_id"`
	ApproverName string    `json:"approver_name"`
	ApproverRole string    `json:"approver_role"`
	Status       string    `json:"status"`       // pending, approved, rejected, skipped
	Decision     string    `json:"decision"`
	Comments     string    `json:"comments"`
	DecidedAt    time.Time `json:"decided_at"`
	DueBy        time.Time `json:"due_by"`
}

// ChangeLogEntry records an audit trail entry.
type ChangeLogEntry struct {
	Timestamp   time.Time `json:"timestamp"`
	UserID      string    `json:"user_id"`
	UserName    string    `json:"user_name"`
	FieldName   string    `json:"field_name"`
	OldValue    string    `json:"old_value"`
	NewValue    string    `json:"new_value"`
	ChangeType  string    `json:"change_type"` // create, update, delete, status_change
	Source      string    `json:"source"`      // ui, api, batch, integration
}

// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
//  API INPUT / OUTPUT TYPES
// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

// CreateCustomerInput is the input for creating a customer.
type CreateCustomerInput struct {
	AccountGroup      string    `json:"account_group"`
	CustomerType      string    `json:"customer_type"`
	Name1             string    `json:"name1"`
	Name2             string    `json:"name2"`
	LegalName         string    `json:"legal_name"`
	IndustryCode      string    `json:"industry_code"`
	Phone             string    `json:"phone"`
	Email             string    `json:"email"`
	MainAddress       Address   `json:"main_address"`
	Currency          string    `json:"currency"`
	PaymentTermsCode  string    `json:"payment_terms_code"`
	SalesOrg          string    `json:"sales_org"`
	DistributionChannel string  `json:"distribution_channel"`
	Division          string    `json:"division"`
	TaxNumber1        string    `json:"tax_number_1"`
	CreditLimit       float64   `json:"credit_limit"`
	CustomFields      map[string]string `json:"custom_fields"`
}

// CreateOrderInput is the input for creating a sales order.
type CreateOrderInput struct {
	OrderType           string           `json:"order_type"`
	SoldToPartyID       string           `json:"sold_to_party_id"`
	ShipToPartyID       string           `json:"ship_to_party_id"`
	RequestedDeliveryDate time.Time      `json:"requested_delivery_date"`
	Currency            string           `json:"currency"`
	PaymentTermsCode    string           `json:"payment_terms_code"`
	IncotermsCode       string           `json:"incoterms_code"`
	IncotermsLocation1  string           `json:"incoterms_location_1"`
	CustomerPO          string           `json:"customer_po"`
	Items               []CreateOrderItemInput `json:"items"`
	HeaderText          string           `json:"header_text"`
	CustomFields        map[string]string `json:"custom_fields"`
}

// CreateOrderItemInput is the input for a sales order line item.
type CreateOrderItemInput struct {
	ProductID           string  `json:"product_id"`
	Quantity            float64 `json:"quantity"`
	UnitOfMeasure       string  `json:"unit_of_measure"`
	RequestedDeliveryDate time.Time `json:"requested_delivery_date"`
	ItemText            string  `json:"item_text"`
	CustomerMaterialNum string  `json:"customer_material_number"`
}

// DashboardStatsResponse is the summary for the sales dashboard.
type DashboardStatsResponse struct {
	TotalCustomers      int     `json:"total_customers"`
	ActiveCustomers     int     `json:"active_customers"`
	OpenQuotations      int     `json:"open_quotations"`
	QuotationValue      float64 `json:"quotation_value"`
	OpenOrders          int     `json:"open_orders"`
	OrderValue          float64 `json:"order_value"`
	OpenDeliveries      int     `json:"open_deliveries"`
	OpenInvoices        int     `json:"open_invoices"`
	OverdueInvoices     int     `json:"overdue_invoices"`
	OverdueAmount       float64 `json:"overdue_amount"`
	RevenueThisMonth    float64 `json:"revenue_this_month"`
	RevenueThisQuarter  float64 `json:"revenue_this_quarter"`
	RevenueThisYear     float64 `json:"revenue_this_year"`
	AvgOrderValue       float64 `json:"avg_order_value"`
	ConversionRate      float64 `json:"conversion_rate"`
	TopCustomers        []TopCustomerEntry `json:"top_customers"`
	RevenueByMonth      []MonthlyRevenue   `json:"revenue_by_month"`
	OrdersByStatus      map[string]int     `json:"orders_by_status"`
	OpenReturns         int     `json:"open_returns"`
	ReturnRate          float64 `json:"return_rate"`
	DSO                 float64 `json:"days_sales_outstanding"`
}

// TopCustomerEntry shows a top customer by revenue.
type TopCustomerEntry struct {
	CustomerID   string  `json:"customer_id"`
	CustomerName string  `json:"customer_name"`
	Revenue      float64 `json:"revenue"`
	OrderCount   int     `json:"order_count"`
}

// MonthlyRevenue is a data point for revenue charts.
type MonthlyRevenue struct {
	Month   string  `json:"month"`
	Revenue float64 `json:"revenue"`
	Orders  int     `json:"orders"`
}
