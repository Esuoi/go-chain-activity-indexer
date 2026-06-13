import type { PropsWithChildren } from "react";

type SpotlightCardProps = PropsWithChildren<{
  className?: string;
}>;

export function SpotlightCard({ children, className = "" }: SpotlightCardProps) {
  return <div className={`spotlight-card ${className}`}>{children}</div>;
}

export function SplitHeadline({ text }: { text: string }) {
  return (
    <h1 className="split-headline" aria-label={text}>
      {text.split(" ").map((word, index) => (
        <span key={`${word}-${index}`} style={{ animationDelay: `${index * 90}ms` }}>
          {word}
        </span>
      ))}
    </h1>
  );
}

export function CountUpStat({ value, label }: { value: number; label: string }) {
  return (
    <div className="count-up-stat">
      <strong>{value.toLocaleString()}</strong>
      <span>{label}</span>
    </div>
  );
}

export function ShinyText({ children }: PropsWithChildren) {
  return <span className="shiny-text">{children}</span>;
}
