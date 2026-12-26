import { cn } from "cn";

import type { ContatoDaLista } from "../api/contatos";
import { formatarTelefone, rotuloDoContato, ultimaAtividade } from "../formatacao";

interface Props {
  contato: ContatoDaLista;
  aoAbrir: (conversaId: string) => void;
}

const CANAL = { whatsapp: "WhatsApp", instagram: "Instagram" } as const;

function Nome({ contato }: { contato: ContatoDaLista }) {
  const rotulo = rotuloDoContato(contato);
  return (
    <div className="flex min-w-0 items-center gap-2">
      {contato.conversaId ? (
        // sem handler próprio: o clique e o Enter sobem para a linha
        <button
          type="button"
          title={rotulo}
          className="min-w-0 truncate text-left font-medium hover:underline"
        >
          {rotulo}
        </button>
      ) : (
        <span title={rotulo} className="min-w-0 truncate font-medium">
          {rotulo}
        </span>
      )}
      {contato.bloqueado && (
        <span className="shrink-0 rounded border px-1 text-[11px] leading-4 text-texto-2">
          Bloqueado
        </span>
      )}
      {!contato.conversaId && (
        <span className="shrink-0 text-xs text-muted-foreground">Sem conversa</span>
      )}
    </div>
  );
}

function Etiquetas({ etiquetas }: { etiquetas: string[] }) {
  return (
    <div className="flex gap-1 overflow-hidden" title={etiquetas.join(", ")}>
      {etiquetas.map((e) => (
        <span key={e} className="shrink-0 rounded bg-muted px-1.5 text-xs leading-5">
          {e}
        </span>
      ))}
    </div>
  );
}

export function LinhaDoContato({ contato, aoAbrir }: Props) {
  const { conversaId } = contato;
  const etapa = contato.etapa ?? "—";
  return (
    <tr
      onClick={conversaId ? () => aoAbrir(conversaId) : undefined}
      className={cn("h-9 border-t", conversaId && "cursor-pointer hover:bg-pairar")}
    >
      <td className="pr-3 pl-3">
        <Nome contato={contato} />
      </td>
      <td className="pr-3 text-texto-2">{CANAL[contato.canal]}</td>
      <td className="truncate pr-3 text-texto-2 tabular-nums">
        {contato.telefone ? formatarTelefone(contato.telefone) : "—"}
      </td>
      <td className="pr-3">
        <Etiquetas etiquetas={contato.etiquetas} />
      </td>
      <td className="truncate pr-3 text-texto-2" title={etapa}>
        {etapa}
      </td>
      <td className="pr-3 text-right whitespace-nowrap text-texto-2 tabular-nums">
        {ultimaAtividade(contato.ultimaAtividade)}
      </td>
    </tr>
  );
}
