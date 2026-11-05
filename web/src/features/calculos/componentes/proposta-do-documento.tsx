import { Button } from "@/ui/button";

import type { PropostaDoDocumento } from "../api/leitura";
import type { LeituraDoDocumento } from "./use-leitura-do-documento";

// o que a IA leu, campo a campo com o trecho, antes de entrar na planilha (spec 035, C7)
export function PropostaDoDocumento({ l, p }: { l: LeituraDoDocumento; p: PropostaDoDocumento }) {
  return (
    <div className="space-y-3">
      <p className="text-xs text-muted-foreground">
        {l.nomeDoArquivo}
        {p.tipoDoDocumento !== null && ` · ${p.tipoDoDocumento}`}
      </p>
      <CorpoDaProposta l={l} p={p} />
      <Contexto p={p} />
      <div className="flex gap-2">
        <Button onClick={l.confirmar} disabled={l.quantosAceitos === 0}>
          Preencher a planilha
        </Button>
        <Button variante="fantasma" onClick={l.descartar}>
          Descartar
        </Button>
      </div>
      <p className="text-[11px] text-muted-foreground">
        A IA propõe, você confirma. Só entra o que estiver marcado, e tudo continua editável.
      </p>
    </div>
  );
}

function CorpoDaProposta({ l, p }: { l: LeituraDoDocumento; p: PropostaDoDocumento }) {
  if (!p.reconhecido)
    return (
      <p role="status" className="rounded-lg border p-3 text-xs text-muted-foreground">
        {p.observacao ?? "Não reconheci este arquivo como documento do INSS."}
      </p>
    );
  if (l.itens.length === 0)
    return (
      <p role="status" className="rounded-lg border p-3 text-xs text-muted-foreground">
        Reconheci o documento, mas ele não trouxe DIB, DER nem RMI. Talvez seja outra página do
        processo.
      </p>
    );
  return (
    <ul className="space-y-2">
      {l.itens.map((i) => (
        <li key={i.campo} className="rounded-lg border p-2.5">
          <label className="flex items-baseline gap-2">
            <input
              type="checkbox"
              checked={l.aceito(i.campo)}
              onChange={() => l.alternar(i.campo)}
            />
            <span className="text-xs text-muted-foreground">{i.rotulo}</span>
            <span className="ml-auto text-sm font-medium tabular-nums">{i.valor}</span>
          </label>
          {i.trecho !== null && (
            <p className="mt-1 text-[11px] text-muted-foreground italic">“{i.trecho}”</p>
          )}
        </li>
      ))}
    </ul>
  );
}

// dados que a planilha não usa, mostrados para a pessoa saber de quem é o documento
function Contexto({ p }: { p: PropostaDoDocumento }) {
  const linhas: [string, string | null][] = [
    ["Beneficiário", p.nome],
    ["Benefício", p.especie],
    ["NB", p.nb],
  ];
  const visiveis = linhas.filter((x): x is [string, string] => x[1] !== null);
  const indeferido = p.resultado === "indeferido" && p.motivoDoIndeferimento !== null;
  if (visiveis.length === 0 && !indeferido && (p.observacao === null || !p.reconhecido))
    return null;
  return (
    <div className="space-y-1 text-[11px] text-muted-foreground">
      {visiveis.map(([r, v]) => (
        <p key={r}>
          {r}: <span className="text-foreground">{v}</span>
        </p>
      ))}
      {indeferido && <p>Motivo do indeferimento: {p.motivoDoIndeferimento}</p>}
      {p.reconhecido && p.observacao !== null && <p>{p.observacao}</p>}
    </div>
  );
}
