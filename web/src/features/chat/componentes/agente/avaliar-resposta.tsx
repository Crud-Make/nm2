import { useState } from "react";

import { cn } from "cn";

import { useAvaliarResposta, type CacoAvaliacao } from "../../api/caco";
import { useSouAdmin } from "../../api/conectores";
import { IconeChat } from "../icones";

const botao =
  "inline-flex items-center rounded px-1.5 py-0.5 text-xs text-muted-foreground hover:bg-muted hover:text-foreground";

// para onde foi a resposta certa (spec 113, item 13)
const DESTINO: Record<NonNullable<CacoAvaliacao["destino"]>, string> = {
  escritorio: "Vale para todo o escritório",
  proposta: "Foi para a direção decidir; até lá vale para você",
  cliente: "Ficou na memória do cliente",
  pessoa: "Ficou só na sua memória",
};

const recado = (a?: CacoAvaliacao) => (a?.destino ? DESTINO[a.destino] : "Obrigado");

// 👍/👎 discretos abaixo da resposta do Caco; o 👎 pede "o que errou?" e vira correção na memória dele
export function AvaliarResposta({ id }: { id: string }) {
  const avaliar = useAvaliarResposta();
  const [nota, setNota] = useState<1 | -1 | null>(null);
  const [aberto, setAberto] = useState(false);
  const [motivo, setMotivo] = useState("");
  const [certa, setCerta] = useState("");
  const admin = useSouAdmin();

  function enviar(n: 1 | -1, m?: string, r?: string) {
    avaliar.mutate({ id, nota: n, motivo: m, respostaCerta: r }, { onSuccess: () => setNota(n) });
  }

  return (
    <div className="mt-1 inline-flex flex-col gap-1">
      <div className="inline-flex items-center gap-0.5">
        <button
          type="button"
          aria-label="Boa resposta"
          aria-pressed={nota === 1}
          disabled={avaliar.isPending}
          onClick={() => {
            setAberto(false);
            enviar(1);
          }}
          className={cn(botao, nota === 1 && "text-foreground")}
        >
          <IconeChat nome="gostei" classe="size-3.5" />
        </button>
        <button
          type="button"
          aria-label="Resposta errada"
          aria-pressed={nota === -1}
          disabled={avaliar.isPending}
          onClick={() => setAberto((v) => !v)}
          className={cn(botao, nota === -1 && "text-foreground")}
        >
          <IconeChat nome="naoGostei" classe="size-3.5" />
        </button>
        {avaliar.isError && <span className="text-xs text-destructive">Não deu para salvar</span>}
        {nota !== null && !aberto && <span role="status" className="text-xs text-muted-foreground">{recado(avaliar.data)}</span>}
      </div>
      {aberto && (
        <form
          className="flex flex-col items-start gap-1"
          onSubmit={(e) => {
            e.preventDefault();
            enviar(-1, motivo.trim() || undefined, certa.trim() || undefined);
            setAberto(false);
          }}
        >
          <input
            autoFocus
            value={motivo}
            maxLength={300}
            onChange={(e) => setMotivo(e.target.value)}
            placeholder="O que errou?"
            aria-label="O que errou?"
            className="h-7 w-64 rounded border bg-background px-2 text-xs"
          />
          <textarea
            value={certa}
            maxLength={2000}
            rows={3}
            onChange={(e) => setCerta(e.target.value)}
            placeholder="Qual é a resposta certa?"
            aria-label="Qual é a resposta certa?"
            className="w-64 rounded border bg-background px-2 py-1 text-xs"
          />
          <span className="text-[11px] text-muted-foreground">
            {admin.data === true
              ? "Vale para todo o escritório e entra em Correções do Caco. Se citar cliente, processo ou tarefa privada, não vale para todos."
              : "Vale para você; se servir a todos, a direção decide. Sobre um cliente, fica na memória dele."}
          </span>
          <button type="submit" disabled={avaliar.isPending} className={botao}>
            Enviar
          </button>
        </form>
      )}
    </div>
  );
}
