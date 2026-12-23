package database

import (
	"fmt"

	"github.com/rera/property-platform/backend/internal/models"
	"gorm.io/gorm"
)

// The website copy below is the client's proposed text from the NestSpace
// master specification. The legal pages are drafts: the specification asks
// for review by a Maharashtra real-estate lawyer before public launch.

const agentRegistration = "MahaRERA Agent Registration No.: A031262504031 " +
	"(NESTSPACE, proprietor Nadeem Shaikh), valid 19/12/2025 to 18/12/2030."

const pageAbout = `<p>NestSpace is a Pune-based real estate consultancy and property information platform operated by a registered real estate agent. We aim to make property discovery simpler by helping customers explore residential projects, resale properties and rental listings, and by connecting buyers, tenants, property owners, brokers and developers.</p>
<p>Our platform provides property-related information and enquiry facilities to help users take the next step in their property search. We encourage users to independently verify property details, ownership documents, approvals, pricing, availability and other relevant information before making any decision or payment.</p>
<p>NestSpace is registered as a real estate agent with MahaRERA. Agent Registration No.: A031262504031. This registration does not mean that MahaRERA endorses or guarantees NestSpace, any listing, project, builder or transaction.</p>`

const pageContact = `<p>Looking to buy, rent or sell a property in Pune? Contact our team or submit your requirement using the enquiry form. We will review your enquiry and contact you using the details provided.</p>
<p><strong>Call:</strong> <a href="tel:+919373238195">+91 9373238195</a><br><strong>Service area:</strong> Pune, Maharashtra</p>`

// The specification's draft says "verify mobile numbers"; the OTP update
// that supersedes it uses email verification, so both are named.
const pagePrivacy = `<p>NestSpace collects information users submit through registration, property enquiries, property listings, broker profiles, career applications, OTP verification and brochure-access forms. This may include name, mobile number, email address, property preferences, listing information and documents voluntarily submitted by users.</p>
<p>We use this information to create and manage accounts, verify email addresses and mobile numbers, respond to enquiries, process property listings, provide requested brochures, prevent misuse, maintain platform security and improve services. Enquiry details may be shared with the relevant property owner, broker, developer or service provider only where necessary to respond to the user's request and in accordance with applicable law and the notice/consent given to the user.</p>
<p>OTP verification is not consent to receive promotional messages. Promotional SMS, WhatsApp or email communications must use separate optional consent. Users may withdraw marketing consent using the method stated in the communication or by contacting NestSpace.</p>
<p>NestSpace uses reasonable technical and organisational safeguards and limits access to authorised personnel. Information is retained only as long as reasonably required for the stated purpose, legal compliance, dispute resolution and security. Users may request access, correction or deletion, subject to applicable legal obligations.</p>
<p>For privacy requests or complaints, contact NestSpace at <a href="tel:+919373238195">+91 9373238195</a>. This policy may be updated when services or legal requirements change.</p>`

const pageRERA = `<p>NestSpace operates as a real estate agent registered with Maharashtra Real Estate Regulatory Authority (MahaRERA). Agent Registration No.: A031262504031. This registration is subject to the Real Estate (Regulation and Development) Act, 2016 and applicable Maharashtra rules and regulations.</p>
<p>Project RERA registration details will be displayed wherever applicable. Users should independently verify the project's registration, promoter details, approvals and other records on the official MahaRERA website before making a booking or payment. NestSpace will not advertise or facilitate the sale of a project required to be registered under RERA unless the required registration is in place. Any claimed exemption must be checked before publication.</p>
<p>Some listings, including certain resale or rental listings, may be subject to different legal requirements depending on the facts and applicable law. A listing must not be labelled "RERA exempt" without verification. Display of information on NestSpace does not mean that MahaRERA has approved or endorsed NestSpace, a project, a property, a promoter or a transaction.</p>
<p>Property information may be supplied by owners, brokers, builders or other sources and may change. Users must independently verify title, ownership, authority to sell or rent, approvals, area, price, availability, possession, amenities and all relevant documents before entering into a transaction. Nothing on the platform replaces legal, financial or technical due diligence.</p>`

const pageTerms = `<p>By accessing or using NestSpace, users agree to use the platform lawfully and provide accurate, current and complete information. Users must not upload false, misleading, duplicate, unauthorised, infringing or unlawful content, or misuse another person's contact details, documents, photographs or account.</p>
<p>NestSpace provides property information, listing and enquiry facilities. Unless expressly agreed in a separate written agreement, NestSpace is not the seller, landlord, buyer, tenant, builder or party to a property transaction. Users are responsible for independently checking property details, authority, title, approvals, terms, payment instructions and the identity of the person they deal with.</p>
<p>NestSpace may review, reject, edit for presentation, suspend or remove listings that appear inaccurate, incomplete, unlawful, duplicated, unauthorised or inconsistent with platform rules. Publication does not guarantee every statement in a listing. Users must promptly update or remove listings that are no longer available or accurate.</p>
<p>Property owners and brokers must identify their role and have the authority or permission required to publish a listing. Any brokerage, commission or service fee must be disclosed clearly before a customer proceeds. Users should verify the recipient and obtain written terms and receipts before making payments.</p>
<p>NestSpace may change platform features, suspend access for misuse and update these terms. Nothing in these terms excludes liability that cannot lawfully be excluded. Disputes will be handled under applicable Indian law and by courts/authorities having jurisdiction as determined by law.</p>`

const pagePostFree = `<p>Are you a property owner or broker looking to sell or rent out a property in Pune? Submit your property details, photos, price or rent, location and contact information through NestSpace. Basic Rent and Sell listing submission is currently free for owners and brokers. All submissions are subject to review and approval before publication.</p>
<p>Please provide accurate information and ensure that you are the owner or are authorised to publish the property. Keep the listing updated and inform NestSpace when the property is sold, rented or no longer available. Free listing submission does not mean NestSpace guarantees a sale, rental, enquiry or transaction.</p>`

const pageBrokers = `<p>NestSpace provides brokers with a platform to submit eligible property listings and receive customer enquiries. Broker registration and basic Rent/Sell listing submission are currently free during the initial launch phase. Listings are subject to verification, admin review and approval.</p>
<p>Brokers must provide accurate contact and property details, confirm that they are authorised to market the property, disclose their brokerage to prospective customers before proceeding, and comply with applicable laws and platform terms. Brokers are responsible for their own representations, customer arrangements and brokerage agreements.</p>`

// pendingLegal is the holding text for a legal page whose wording has not been
// supplied. It invents no terms.
func pendingLegal(name string) string {
	return "<p>Our " + name + " is being prepared and is pending legal review. " +
		"Until it is published, please contact NestSpace at " +
		`<a href="tel:+919373238195">+91 9373238195</a> with any question.</p>` +
		"<p>Please also read our <a href=\"/page/terms-and-conditions\">Terms &amp; Conditions</a>, " +
		"<a href=\"/page/privacy-policy\">Privacy Policy</a> and " +
		"<a href=\"/page/rera-disclaimer\">RERA Disclaimer</a>.</p>"
}

// oldPageText is what earlier versions seeded. A page still holding exactly
// this text was never edited, so it is safe to replace with the new copy.
var oldPageText = map[string]string{
	"about-us": "<p>We help home buyers discover RERA-registered residential projects across India, " +
		"starting with Pune. Every project listed on the platform is submitted by a verified builder " +
		"and reviewed by our team before it is published.</p>",
	"contact-us": "<p>Write to us at support@example.com for help with a listing or an inquiry.</p>",
	"privacy-policy": "<p>We collect only the information needed to connect buyers with builders. " +
		"Marketing communication is sent only where you have given explicit consent, and you can " +
		"withdraw that consent at any time from your account settings.</p>",
	"terms-and-conditions": "<p>Use of this platform is subject to these terms.</p>",
	"rera-disclaimer": "<p>Project information, including RERA registration details, is supplied by the " +
		"builder. While we verify registration numbers against the details submitted to us, buyers " +
		"must independently verify every project and its regulatory approvals with the relevant RERA " +
		"authority before making a purchase decision. This platform is not a party to any transaction " +
		"between a buyer and a builder.</p>",
}

func sitePages() []models.StaticPage {
	agent := "<p><em>" + agentRegistration + "</em></p>"
	page := func(title, slug, content string) models.StaticPage {
		return models.StaticPage{Title: title, Slug: slug, Content: content,
			MetaTitle: title + " | NestSpace", IsPublished: true}
	}
	return []models.StaticPage{
		page("About Us", "about-us", pageAbout),
		page("Contact Us", "contact-us", pageContact),
		page("Privacy Policy", "privacy-policy", pagePrivacy),
		page("Terms & Conditions", "terms-and-conditions", pageTerms),
		page("RERA Disclaimer", "rera-disclaimer", pageRERA+agent),
		page("Post Your Property Free", "post-property-free", pagePostFree),
		page("For Brokers", "for-brokers", pageBrokers),
		page("Property Listing Disclaimer", "property-listing-disclaimer", pendingLegal("Property Listing Disclaimer")),
		page("Broker Terms & Conditions", "broker-terms", pendingLegal("Broker Terms & Conditions")),
		page("Owner Terms & Conditions", "owner-terms", pendingLegal("Owner Terms & Conditions")),
		page("Builder / Developer Terms", "builder-terms", pendingLegal("Builder / Developer Terms")),
		page("Refund & Cancellation Policy", "refund-cancellation-policy", pendingLegal("Refund & Cancellation Policy")),
		page("Grievance Redressal Policy", "grievance-redressal", pendingLegal("Grievance Redressal Policy")),
		page("Cookie Policy", "cookie-policy", pendingLegal("Cookie Policy")),
	}
}

// seedStaticPages creates any missing page and upgrades pages that still hold
// the text an earlier version seeded. A page an administrator has edited is
// left alone.
func seedStaticPages(db *gorm.DB) error {
	for _, p := range sitePages() {
		var existing models.StaticPage
		err := db.Where("slug = ?", p.Slug).Limit(1).Find(&existing).Error
		if err != nil {
			return fmt.Errorf("load page %s: %w", p.Slug, err)
		}
		if existing.ID == 0 {
			if err := db.Create(&p).Error; err != nil {
				return fmt.Errorf("seed page %s: %w", p.Slug, err)
			}
			continue
		}
		if old, ok := oldPageText[p.Slug]; ok && existing.Content == old {
			if err := db.Model(&existing).Updates(map[string]any{
				"title": p.Title, "content": p.Content, "meta_title": p.MetaTitle,
			}).Error; err != nil {
				return fmt.Errorf("update page %s: %w", p.Slug, err)
			}
		}
	}
	return nil
}
