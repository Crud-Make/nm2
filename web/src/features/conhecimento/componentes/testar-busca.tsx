import { useState, type FormEvent } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useBuscar, type ResultadoDaBusca } from "../api/conhecimento";
import { nota } from "../formatacao";

export function TestarBusca() {
  const [pergunta, setPergunta] = useState("");
  const buscar = useBuscar();
  function enviar(evento: FormEvent) {
    evento.preventDefault();
    buscar.mutate(pergunta.trim());
  }
  return (
    <section
      aria-labelledby="testar-busca"
      className="max-w-3xl space-y-3 pt-2"
    >
      <div className="space-y-1">
        <h2 id="testar-busca" className="text-base font-semibold">
          Testar a busca
        </h2>
        <p className="text-sm text-muted-foreground">
          Mostra o que o agente de Atendimento acharia nos materiais escolhidos
          para ele.
        </p>
      </div>
      <form onSubmit={enviar} className="flex flex-wrap items-end gap-2">
        <div className="min-w-0 flex-1 basis-64 space-y-1">
          <Label htmlFor="pergunta">Pergunta do cliente</Label>
          <Input
            id="pergunta"
            value={pergunta}
            onChange={(e) => setPergunta(e.target.value)}
          />
        </div>
        <Button
          type="submit"
          disabled={pergunta.trim() === "" || buscar.isPending}
        >
          {buscar.isPending ? "Buscando…" : "Buscar trechos"}
        </Button>
      </form>
      {buscar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {ehStatus(buscar.error, 503)
            ? "A busca está parada: falta a chave do provedor, a conta está sem crédito ou ele não respondeu. Tente de novo mais tarde."
            : "Não foi possível buscar. Tente de novo."}
        </p>
      )}
      {buscar.data !== undefined && <Resultado resultado={buscar.data} />}
    </section>
  );
}

function Resultado({ resultado }: { resultado: ResultadoDaBusca }) {
  if (resultado.itens.length === 0) {
    const melhor =
      resultado.melhorNota === undefined
        ? "Nenhum trecho parecido."
        : `Melhor nota ${nota(resultado.melhorNota)}, abaixo do mínimo de ${nota(resultado.limiar)}.`;
    return (
      <p className="text-sm">
        A base não tem essa resposta: o Caco diria que vai confirmar. {melhor}
      </p>
    );
  }
  const soPorPalavra = resultado.soPorPalavra === true;
  return (
    <div className="space-y-3">
      {soPorPalavra && (
        <p role="status" className="text-sm text-muted-foreground">
          A busca por significado está parada; estes trechos vieram só por
          palavra. Quem administra a plataforma deve conferir a chave da OpenAI
          em Conexões, Chaves de IA.
        </p>
      )}
      <ol className="divide-y border-y">
        {resultado.itens.map((t, i) => (
          <li key={i} className="space-y-1 py-3">
            <p className="flex justify-between gap-4 text-xs text-muted-foreground">
              <span className="truncate">{t.fonte}</span>
              {!soPorPalavra && (
                <span className="tabular-nums">nota {nota(t.nota)}</span>
              )}
            </p>
            <p className="text-sm whitespace-pre-wrap">{t.conteudo}</p>
          </li>
        ))}
      </ol>
    </div>
  );
}
