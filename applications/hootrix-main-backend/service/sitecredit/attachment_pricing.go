package sitecredit

const (
	defaultQiniuStorageCNYPerGB = 0.148
	defaultAttachmentMarkup     = 5.0
	defaultCreditCNYAnchor        = 0.068
	bytesPerGB                    = 1073741824.0
)

func qiniuStorageCNYPerGB() float64 {
	v := envFloat("QINIU_STORAGE_CNY_PER_GB", defaultQiniuStorageCNYPerGB)
	if v <= 0 {
		return defaultQiniuStorageCNYPerGB
	}
	return v
}

func attachmentStorageMarkup() float64 {
	v := envFloat("ATTACHMENT_STORAGE_MARKUP", defaultAttachmentMarkup)
	if v <= 0 {
		return defaultAttachmentMarkup
	}
	return v
}

func creditCNYAnchor() float64 {
	v := envFloat("CREDIT_CNY_ANCHOR", defaultCreditCNYAnchor)
	if v <= 0 {
		return defaultCreditCNYAnchor
	}
	return v
}

// CalculateAttachmentCredits bills uploaded attachment bytes at Qiniu storage rate × markup.
func CalculateAttachmentCredits(fileSizeBytes float64) float64 {
	if fileSizeBytes <= 0 {
		return 0
	}
	costCNY := (fileSizeBytes / bytesPerGB) * qiniuStorageCNYPerGB() * attachmentStorageMarkup()
	return roundCredits(costCNY / creditCNYAnchor())
}

// AttachmentPricingPublic is exposed on the credits API for Billing UI.
type AttachmentPricingPublic struct {
	QiniuCNYPerGB   float64 `json:"qiniu_cny_per_gb"`
	Markup          float64 `json:"markup"`
	UserCNYPerGB    float64 `json:"user_cny_per_gb"`
	CreditsPerGB    float64 `json:"credits_per_gb"`
	CreditCNYAnchor float64 `json:"credit_cny_anchor"`
}

func AttachmentPricingInfo() AttachmentPricingPublic {
	q := qiniuStorageCNYPerGB()
	m := attachmentStorageMarkup()
	user := q * m
	anchor := creditCNYAnchor()
	return AttachmentPricingPublic{
		QiniuCNYPerGB:   q,
		Markup:          m,
		UserCNYPerGB:    user,
		CreditsPerGB:    roundCredits(user / anchor),
		CreditCNYAnchor: anchor,
	}
}
