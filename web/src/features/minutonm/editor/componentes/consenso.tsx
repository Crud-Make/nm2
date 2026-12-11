import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import { ErroDoConsenso, useConsenso } from "../api/consenso";

function mensagemDeErro(erro: Error): string {
  if (ehStatus(erro, 409)) return "A minuta não está pronta para consulta.";
  if (ehStatus(erro, 429)) return "Muitos pedidos seguidos. Espere um minuto.";
  if (
    erro instanceof ErroDoConsenso &&
    (erro.status === 422 || erro.status === 503)
  ) {
    return erro.detalhe ?? "Não deu para consultar os modelos agora.";
  }
  return "Não deu para consultar os modelos. Tente de novo.";
}

function Lista({ titulo, itens }: { titulo: string; itens: string[] }) {
  if (itens.length === 0) return null;
  return (
    <div>
      <p className="text-xs text-muted-foreground">{titulo}</p>
      <ul className="list-disc space-y-1 pl-4 text-sm">
        {itens.map((i) => (
          <li key={i}>{i}</li>
        ))}
      </ul>
    </div>
  );
}

// a mesma pergunta vai a três modelos; a síntese mostra onde concordam e onde não (spec 066-C)
export function Consenso({ minutaId }: { minutaId: string }) {
  const consenso = useConsenso(minutaId);
  const [pergunta, setPergunta] = useState("");
  const r = consenso.data;
  return (
    <section aria-label="Consenso entre modelos" className="space-y-2">
      <h2 className="text-[13px] font-semibold">Consenso entre modelos</h2>
      <textarea
        aria-label="Pergunta sobre a minuta"
        className="w-full rounded-md border p-2 text-sm"
        rows={3}
        maxLength={4000}
        value={pergunta}
        onChange={(e) => setPergunta(e.target.value)}
        placeholder="Pergunte algo sobre a minuta"
      />
      <Button
        className="h-8"
        disabled={pergunta.trim() === "" || consenso.isPending}
        onClick={() => consenso.mutate(pergunta)}
      >
        Consultar
      </Button>
      {consenso.isPending && (
        <p className="text-xs text-muted-foreground" aria-live="polite">
          Consultando os modelos…
        </p>
      )}
      {consenso.isError && (
        <p role="alert" className="text-xs text-destructive">
          {mensagemDeErro(consenso.error)}
        </p>
      )}
      {r && (
        <div className="space-y-2" aria-live="polite">
          <p className="text-xs text-muted-foreground">Resposta recomendada</p>
          <p className="whitespace-pre-wrap rounded-md bg-muted p-2 text-sm">
            {r.recomendada}
          </p>
          <Lista titulo="Pontos de acordo" itens={r.acordos} />
          <Lista titulo="Divergências" itens={r.divergencias} />
          {r.opinioes.map((o) => (
            <details key={o.modelo} className="text-sm">
              <summary className="cursor-pointer text-xs">
                {o.modelo}
                {o.motivoFalha ? ` — ficou de fora: ${o.motivoFalha}` : ""}
              </summary>
              {o.texto && <p className="whitespace-pre-wrap p-2">{o.texto}</p>}
            </details>
          ))}
        </div>
      )}
    </section>
  );
}
