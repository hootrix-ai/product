import { LegalDocument } from "@/components/marketing/legal-document";
import { TERMS_SECTIONS } from "@/lib/legal-sections";

export default function TermsPage() {
  return <LegalDocument document="terms" sections={TERMS_SECTIONS} />;
}
