import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import {
  useCitacoes,
  useConferirCitacoes,
  type Citacao,
} from "../api/citacoes";
import type { Salvamento } from "./use-salvar";

function avisoDaConferencia(erro: Error): string {
  if (ehStatus(erro, 409)) {
    return "A minuta mudou antes da conferência. Recarregamos o texto; confira de novo.";
  }
  if (ehStatus(erro, 429))
    return "Muitas conferências seguidas. Espere um minuto.";
  return "Não deu para conferir as citações. Tente de novo.";
}

// o que não está no acervo vira [CONFERIR] numa versão nova; com texto não salvo, salvar vem antes
function useConferir(minutaId: string, salvamento: Salvamento) {
  const conferir = useConferirCitacoes(minutaId);
  const [aviso, setAviso] = useState<string | null>(null);
  const pedir = () => {
    setAviso(null);
    conferir.mutate(salvamento.versaoBase, {
      onSuccess: (r) => {
        if (r.versaoAtual !== salvamento.versaoBase)
          void salvamento.trazerDoServidor();
      },
      onError: (erro) => {
        setAviso(avisoDaConferencia(erro));
        if (ehStatus(erro, 409)) void salvamento.trazerDoServidor();
      },
    });
  };
  return { pedir, conferindo: conferir.isPending, aviso };
}

function ItemDaCitacao({ citacao }: { citacao: Citacao }) {
  const conferida = citacao.estado === "conferida";
  return (
    <li className="space-y-0.5 py-2">
      <p className="text-sm">{citacao.texto}</p>
      <p
        className={
          conferida ? "text-xs text-muted-foreground" : "text-xs text-atencao"
        }
      >
        {conferida ? "Conferida no acervo" : "Conferir"}
        {citacao.tipo === "jurisprudencia" && " · jurisprudência"}
        {citacao.motivo !== undefined && ` · ${citacao.motivo}`}
      </p>
    </li>
  );
}

function ListaDeCitacoes({ minutaId }: { minutaId: string }) {
  const citacoes = useCitacoes(minutaId);
  if (citacoes.isPending) {
    return (
      <Carregando rotulo="Lendo as citações">
        <Esqueleto className="h-24 w-full" />
      </Carregando>
    );
  }
  if (citacoes.isError) {
    return (
      <EstadoErro
        mensagem="Não deu para ler as citações."
        aoTentar={() => void citacoes.refetch()}
      />
    );
  }
  const { itens, versao } = citacoes.data;
  if (itens.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        Nenhuma citação de lei ou julgado.
      </p>
    );
  }
  // as que pedem pesquisa vêm primeiro
  const ordem = [...itens].sort(
    (a, b) =>
      Number(a.estado === "conferida") - Number(b.estado === "conferida"),
  );
  const aConferir = itens.filter((c) => c.estado === "conferir").length;
  return (
    <div>
      <p className="text-xs text-muted-foreground tabular-nums">
        Versão {versao} ·{" "}
        {itens.length === 1 ? "1 citação" : `${itens.length} citações`} ·{" "}
        {aConferir} para conferir
      </p>
      <ul aria-label="Lista de citações" className="divide-y divide-border">
        {ordem.map((c) => (
          <ItemDaCitacao key={c.id} citacao={c} />
        ))}
      </ul>
    </div>
  );
}

export function Citacoes({
  minutaId,
  salvamento,
}: {
  minutaId: string;
  salvamento: Salvamento;
}) {
  const c = useConferir(minutaId, salvamento);
  return (
    <section aria-label="Citações" className="space-y-3">
      <div className="space-y-1">
        <Button
          variante="contorno"
          className="h-8"
          disabled={salvamento.sujo || c.conferindo}
          onClick={c.pedir}
        >
          {c.conferindo ? "Conferindo citações" : "Conferir citações"}
        </Button>
        {salvamento.sujo && (
          <p className="text-xs text-atencao">
            Salve a minuta antes de conferir as citações.
          </p>
        )}
        {c.aviso !== null && (
          <p role="alert" className="text-xs text-destructive">
            {c.aviso}
          </p>
        )}
      </div>
      <ListaDeCitacoes minutaId={minutaId} />
    </section>
  );
}
