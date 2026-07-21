"use client";

import { Fragment, useMemo } from "react";

const REST_TOKEN_RE =
  /(@[\w/-]+|clawhub:[^\s]+|hootrix-ai\/[^\s]+|https?:\/\/[^\s]+|#[^\n]*)/g;

function colorizeRest(text: string) {
  if (!text) return null;

  const parts: React.ReactNode[] = [];
  let lastIndex = 0;
  let match: RegExpExecArray | null;

  REST_TOKEN_RE.lastIndex = 0;
  while ((match = REST_TOKEN_RE.exec(text)) !== null) {
    if (match.index > lastIndex) {
      parts.push(text.slice(lastIndex, match.index));
    }

    const token = match[0];
    const className = token.startsWith("#")
      ? "text-[#6a737d]"
      : token.startsWith("http")
        ? "text-[#7dd3fc]"
        : "text-[#c3e88d]";

    parts.push(
      <span key={match.index} className={className}>
        {token}
      </span>,
    );
    lastIndex = REST_TOKEN_RE.lastIndex;
  }

  if (lastIndex < text.length) {
    parts.push(text.slice(lastIndex));
  }

  return <>{parts}</>;
}

function colorizeLine(line: string) {
  if (/^\s*#/.test(line)) {
    return <span className="text-[#6a737d]">{line}</span>;
  }

  const cmdMatch = line.match(/^(\s*)(\.\/[\w./-]+|openclaw|hermes|curl|docker|npm|compose)\b(.*)$/);
  if (cmdMatch) {
    const [, indent, cmd, rest] = cmdMatch;
    return (
      <>
        {indent}
        <span className="text-[#82aaff]">{cmd}</span>
        {colorizeRest(rest)}
      </>
    );
  }

  return colorizeRest(line) ?? line;
}

type MarketingShellHighlightProps = {
  code: string;
  className?: string;
};

export function MarketingShellHighlight({ code, className }: MarketingShellHighlightProps) {
  const lines = useMemo(() => code.split("\n"), [code]);

  return (
    <code className={className}>
      {lines.map((line, index) => (
        <Fragment key={index}>
          {colorizeLine(line)}
          {index < lines.length - 1 ? "\n" : null}
        </Fragment>
      ))}
    </code>
  );
}
