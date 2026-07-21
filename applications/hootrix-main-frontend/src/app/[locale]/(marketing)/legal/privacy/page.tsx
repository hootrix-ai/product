import { LegalDocument } from "@/components/marketing/legal-document";
import { PRIVACY_SECTIONS } from "@/lib/legal-sections";

export default function PrivacyPage() {
  return <LegalDocument document="privacy" sections={PRIVACY_SECTIONS} />;
}
