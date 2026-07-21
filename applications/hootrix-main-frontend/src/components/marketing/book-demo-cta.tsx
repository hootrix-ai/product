"use client";

import { useBookDemo } from "@/components/marketing/book-demo-context";

type Props = {
  className: string;
  children: React.ReactNode;
};

export function BookDemoCta({ className, children }: Props) {
  const { openBookDemo, externalDemoUrl } = useBookDemo();
  if (externalDemoUrl) {
    return (
      <a href={externalDemoUrl} target="_blank" rel="noopener noreferrer" className={className}>
        {children}
      </a>
    );
  }
  return (
    <button type="button" onClick={openBookDemo} className={className}>
      {children}
    </button>
  );
}
