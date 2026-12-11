import { cn } from "cn";
import type { ReactNode } from "react";

function Svg({
  children,
  className,
}: {
  children: ReactNode;
  className?: string;
}) {
  return (
    <svg
      viewBox="0 0 24 24"
      aria-hidden
      className={cn("size-5 shrink-0", className)}
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      {children}
    </svg>
  );
}

export function IconePlay() {
  return (
    <Svg>
      <path d="M7 4.5v15l12-7.5z" fill="currentColor" />
    </Svg>
  );
}

export function IconePausa() {
  return (
    <Svg>
      <path d="M8 5v14M16 5v14" strokeWidth="3" />
    </Svg>
  );
}

export function IconeMicrofone({ className }: { className?: string }) {
  return (
    <Svg className={cn("size-4", className)}>
      <rect x="9" y="3" width="6" height="11" rx="3" fill="currentColor" />
      <path d="M5.5 11a6.5 6.5 0 0 0 13 0M12 17.5V21" />
    </Svg>
  );
}

export function IconeBaixar() {
  return (
    <Svg>
      <path d="M12 4v11M7 10.5l5 5 5-5M5 20h14" />
    </Svg>
  );
}

export function IconeFechar() {
  return (
    <Svg className="size-6">
      <path d="M6 6l12 12M18 6L6 18" />
    </Svg>
  );
}
