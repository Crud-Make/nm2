import { tamanhoLegivel, urlDoAnexo, type AnexoChat } from "../api/anexos";
import { useMensagens } from "../api/mensagens";

function Item({ a }: { a: AnexoChat & { autor: string } }) {
  return (
    <li>
      <a
        href={urlDoAnexo(a.id)}
        download={a.nomeArquivo}
        className="flex items-center justify-between gap-2 rounded-md px-1 py-1 text-sm hover:bg-pairar"
      >
        <span className="min-w-0">
          <span className="block truncate text-xs">{a.nomeArquivo}</span>
          <span className="block text-[10px] text-muted-foreground">
            {a.autor}
          </span>
        </span>
        <span className="shrink-0 text-[10px] text-muted-foreground tabular-nums">
          {tamanhoLegivel(a.tamanho)}
        </span>
      </a>
    </li>
  );
}

// Arquivos enviados na conversa (spec 041, item 17), das mensagens já carregadas, como no
// PainelInfoConversa do NM ONE; áudio fica de fora, como lá.
export function ArquivosEnviados({ id }: { id: string }) {
  const q = useMensagens(id);
  if (q.isPending) {
    return (
      <p role="status" className="text-xs text-muted-foreground">
        Carregando arquivos
      </p>
    );
  }
  if (q.isError) {
    return (
      <p role="alert" className="text-xs text-destructive">
        Não foi possível carregar os arquivos.
      </p>
    );
  }
  const arquivos = q.data.pages
    .flatMap((p) => p.itens)
    .filter((m) => m.tipo === "arquivo")
    .flatMap((m) =>
      (m.anexos ?? []).map((a) => ({
        ...a,
        autor: m.autorNome ?? "Colaborador",
      })),
    );
  return (
    <div className="space-y-2">
      <h3 className="text-xs font-medium text-muted-foreground">
        Arquivos enviados
      </h3>
      {arquivos.length === 0 ? (
        <p className="text-xs text-muted-foreground">
          Nenhum arquivo compartilhado ainda.
        </p>
      ) : (
        <ul
          aria-label="Arquivos enviados"
          className="max-h-48 space-y-1 overflow-y-auto"
        >
          {arquivos.map((a) => (
            <Item key={a.id} a={a} />
          ))}
        </ul>
      )}
    </div>
  );
}
