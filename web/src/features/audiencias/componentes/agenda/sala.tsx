import type { AudienciaDaLista } from "../../rotulos";

// spec 079, cenário 2: com link, "Entrar na sala" em outra aba; sem link e com local, o local
export function modalidade(a: AudienciaDaLista): string {
  if (a.link !== undefined) return "Por vídeo";
  if (a.local !== undefined) return "Presencial";
  return "Local a definir";
}

export function Sala({ a, grande = false }: { a: AudienciaDaLista; grande?: boolean }) {
  if (a.link !== undefined) {
    return (
      <a
        href={a.link}
        target="_blank"
        rel="noopener noreferrer"
        className={
          grande
            ? "inline-flex h-9 items-center justify-center rounded-lg bg-(--agenda-destaque) px-4 text-sm font-medium text-(--agenda-destaque-texto) hover:opacity-90"
            : "inline-flex h-7 items-center rounded-md border border-(--agenda-destaque) px-2 text-xs font-medium text-(--agenda-destaque) hover:bg-(--agenda-cartao-pairar)"
        }
      >
        Entrar na sala
      </a>
    );
  }
  if (a.local !== undefined) {
    return <p className="text-xs text-(--agenda-suave)">{a.local}</p>;
  }
  return null;
}
