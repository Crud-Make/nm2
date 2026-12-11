import type { ConversaResumo } from "@/api/tipos";

const linha = {
  fill: "none",
  stroke: "currentColor",
  strokeWidth: 2,
  "aria-hidden": true,
} as const;

// fixada, silenciada e favorita ao lado do horário, como no NM ONE
export function IconesDeMarca({ conversa }: { conversa: ConversaResumo }) {
  return (
    <span className="flex shrink-0 items-center gap-1 text-muted-foreground">
      {conversa.favorita && (
        <svg viewBox="0 0 24 24" className="size-3" {...linha}>
          <title>Favorita</title>
          <path d="m12 2 3.1 6.3 6.9 1-5 4.9 1.2 6.8-6.2-3.2-6.2 3.2L7 14.2 2 9.3l6.9-1z" />
        </svg>
      )}
      {conversa.silenciada && (
        <svg viewBox="0 0 24 24" className="size-3" {...linha}>
          <title>Silenciada</title>
          <path d="M8.7 3A6 6 0 0 1 18 8a21 21 0 0 0 .6 5M17 17H3s3-2 3-9a5 5 0 0 1 .3-1.7M10.3 21a1.9 1.9 0 0 0 3.4 0M2 2l20 20" />
        </svg>
      )}
      {conversa.fixada && (
        <svg viewBox="0 0 24 24" className="size-3" {...linha}>
          <title>Fixada</title>
          <path d="M12 17v5M9 10.8a2 2 0 0 1-1.1 1.8l-1.8.9A2 2 0 0 0 5 15.2V17h14v-1.8a2 2 0 0 0-1.1-1.8l-1.8-.9a2 2 0 0 1-1.1-1.8V7a1 1 0 0 1 1-1 2 2 0 0 0 0-4H8a2 2 0 0 0 0 4 1 1 0 0 1 1 1z" />
        </svg>
      )}
    </span>
  );
}
