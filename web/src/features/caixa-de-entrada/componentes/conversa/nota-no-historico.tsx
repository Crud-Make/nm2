import type { Nota } from "@/api/tipos";

import { horarioDaMensagem } from "../../formatacao";

// nota interna: fundo de atenção, nunca sai pelo canal
export function NotaNoHistorico({ nota }: { nota: Nota }) {
  return (
    <li className="mx-auto mt-3.5 w-full max-w-[min(68ch,85%)] rounded-md border border-atencao/30 bg-atencao-fundo px-3 py-2 text-sm">
      <p className="text-[11px] font-semibold text-atencao">
        Nota interna: o cliente não vê
      </p>
      <p className="mt-0.5 break-words whitespace-pre-wrap">{nota.texto}</p>
      <p className="mt-1 text-[11px] text-texto-2 tabular-nums">
        {nota.autor?.nome ?? nota.origem ?? "Sistema"},{" "}
        <time dateTime={nota.criadaEm}>{horarioDaMensagem(nota.criadaEm)}</time>
      </p>
    </li>
  );
}
