import { tamanhoLegivel, urlDoAnexo, type AnexoTarefa } from "../../api/anexos";

// baixa pela sessão (mesma origem), com o nome que foi enviado
export function LinkDoAnexo({ a }: { a: AnexoTarefa }) {
  return (
    <a
      href={urlDoAnexo(a.id)}
      download={a.nome}
      className="flex min-w-0 items-center gap-2 text-sm hover:underline"
    >
      <span className="truncate">{a.nome}</span>
      <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
        {tamanhoLegivel(a.tamanho)}
      </span>
    </a>
  );
}
