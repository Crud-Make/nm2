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
    <div className="flex flex-wrap items-center gap-x-2">
      {contato.conversaId ? (
        // sem handler próprio: o clique e o Enter sobem para a linha
        <button type="button" className="text-left font-medium hover:underline">
          {rotulo}
        </button>
      ) : (
        <span className="font-medium">{rotulo}</span>
      )}
      {contato.bloqueado && (
        <span className="rounded border px-1.5 text-[11px] text-texto-2">Bloqueado</span>
      )}
      {!contato.conversaId && <span className="text-xs text-muted-foreground">Sem conversa</span>}
    </div>
  );
}

export function LinhaDoContato({ contato, aoAbrir }: Props) {
  const { conversaId } = contato;
  return (
    <tr
      onClick={conversaId ? () => aoAbrir(conversaId) : undefined}
      className={cn("border-t align-top", conversaId && "cursor-pointer hover:bg-pairar")}
    >
      <td className="py-2 pr-4 pl-3">
        <Nome contato={contato} />
      </td>
      <td className="py-2 pr-4 text-texto-2">{CANAL[contato.canal]}</td>
      <td className="py-2 pr-4 whitespace-nowrap text-texto-2 tabular-nums">
        {contato.telefone ? formatarTelefone(contato.telefone) : "—"}
      </td>
      <td className="py-2 pr-4">
        <div className="flex flex-wrap gap-1">
          {contato.etiquetas.map((e) => (
            <span key={e} className="rounded bg-muted px-1.5 text-xs">
              {e}
            </span>
          ))}
        </div>
      </td>
      <td className="py-2 pr-4 text-texto-2">{contato.etapa ?? "—"}</td>
      <td className="py-2 pr-3 text-right whitespace-nowrap text-texto-2 tabular-nums">
        {ultimaAtividade(contato.ultimaAtividade)}
      </td>
    </tr>
  );
}
