import { getTranslations } from "next-intl/server";

type LegalDocumentId = "privacy" | "terms";

type LegalDocumentProps = {
  document: LegalDocumentId;
  sections: readonly string[];
};

function splitParagraphs(text: string): string[] {
  return text.split(/\n\n+/).filter((p) => p.trim().length > 0);
}

export async function LegalDocument({ document, sections }: LegalDocumentProps) {
  const t = await getTranslations("legal");

  return (
    <article className="mx-auto max-w-3xl px-4 py-16">
      <header>
        <h1 className="text-3xl font-semibold tracking-tight">{t(`${document}Title`)}</h1>
        <p className="mt-2 text-sm text-muted-foreground">{t(`${document}LastUpdated`)}</p>
        <div className="mt-6 space-y-3 text-sm leading-relaxed text-muted-foreground">
          {splitParagraphs(t(`${document}Intro`)).map((paragraph) => (
            <p key={paragraph.slice(0, 24)}>{paragraph}</p>
          ))}
        </div>
      </header>

      <div className="mt-10 space-y-10">
        {sections.map((id) => {
          const body = t(`${document}Sections.${id}.body`);
          return (
            <section key={id}>
              <h2 className="text-lg font-semibold tracking-tight text-foreground">
                {t(`${document}Sections.${id}.title`)}
              </h2>
              <div className="mt-3 space-y-3 text-sm leading-relaxed text-muted-foreground">
                {splitParagraphs(body).map((paragraph) => (
                  <p key={paragraph.slice(0, 24)}>{paragraph}</p>
                ))}
              </div>
            </section>
          );
        })}
      </div>
    </article>
  );
}
