import { cn } from "cn";

import type { Canal, Mensagem } from "@/api/tipos";

import { nomeDoCanal } from "../formatacao";

export function IconeCanal({ canal, className }: { canal: Canal; className?: string }) {
  const cor = canal === "whatsapp" ? "text-[#1a8f4a]" : "text-[#c2256a]";
  return (
    <svg
      viewBox="0 0 24 24"
      role="img"
      aria-label={nomeDoCanal[canal]}
      className={cn("size-4 shrink-0", cor, className)}
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      {canal === "whatsapp" ? (
        <path d="M3.5 20.5l1.3-4.2A8.5 8.5 0 1 1 8 19.3zM9 8.5c0 3.5 3 6.5 6.5 6.5l1-1.5-2-1-1 1c-1-.5-2-1.5-2.5-2.5l1-1-1-2z" />
      ) : (
        <>
          <rect x="3" y="3" width="18" height="18" rx="5" />
          <circle cx="12" cy="12" r="4" />
          <circle cx="17.5" cy="6.5" r="0.6" fill="currentColor" />
        </>
      )}
    </svg>
  );
}

const descricaoDoStatus: Record<Mensagem["status"], string> = {
  recebida: "Recebida",
  enviada: "Enviada",
  entregue: "Entregue",
  lida: "Lida",
  falhou: "Falhou ao enviar",
};

function corDoStatus(status: Mensagem["status"]): string {
  if (status === "lida") return "text-lido";
  if (status === "falhou") return "text-destructive";
  return "text-muted-foreground";
}

function caminhoDoStatus(status: Mensagem["status"]): string {
  if (status === "falhou") return "M12 3v6M12 13h.01";
  if (status === "entregue" || status === "lida") return "M1 8.5l3.5 3.5L12 4M9 11l1 1 7.5-8";
  return "M5 8.5l3.5 3.5L16 4";
}

export function IconeStatus({ status }: { status: Mensagem["status"] }) {
  return (
    <svg
      viewBox="0 0 24 16"
      role="img"
      aria-label={descricaoDoStatus[status]}
      className={cn("h-3 w-4.5 shrink-0", corDoStatus(status))}
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d={caminhoDoStatus(status)} />
    </svg>
  );
}

export function IconeVoltar() {
  return (
    <svg viewBox="0 0 24 24" className="size-5" fill="none" stroke="currentColor" aria-hidden>
      <path d="M15 18l-6-6 6-6" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}
