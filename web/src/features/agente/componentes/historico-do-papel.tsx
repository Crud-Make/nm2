import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useReverter, useVersoes, type ChaveDoAgente, type VersaoAgente } from "../api/agentes";
import { mensagemDoErro } from "../formatacao";
import { Comparacao } from "./comparacao-de-versoes";
import { autoria, STATUS_DA_VERSAO, TextoDaVersao } from "./versao-das-instrucoes";

export function HistoricoDoPapel({ papel, admin }: { papel: ChaveDoAgente; admin: boolean }) {
  const [aberto, setAberto] = useState(false);
  return (
    <section className="space-y-2">
      <Button
        variante="fantasma"
        className="-ml-2 h-8 px-2"
        aria-expanded={aberto}
        onClick={() => setAberto(!aberto)}
      >
        {aberto ? "Fechar histórico" : "Ver histórico de versões"}
      </Button>
      {aberto && <ListaDeVersoes papel={papel} admin={admin} />}
    </section>
  );
}

function ListaDeVersoes({ papel, admin }: { papel: ChaveDoAgente; admin: boolean }) {
  const consulta = useVersoes(papel, true);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo o histórico">
        <Esqueleto className="h-24 w-full" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler o histórico de versões."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  if (consulta.data.length === 0) {
    return <p className="text-sm text-muted-foreground">Nenhuma versão gravada ainda.</p>;
  }
  // a mais nova primeiro: a anterior de cada versão é a seguinte da lista
  return (
    <ol aria-label="Versões" className="divide-y border-y text-sm">
      {consulta.data.map((versao, i) => (
        <LinhaDaVersao
          key={versao.numero}
          papel={papel}
          versao={versao}
          anterior={consulta.data[i + 1]}
          admin={admin}
        />
      ))}
    </ol>
  );
}

interface PropsDaLinha {
  papel: ChaveDoAgente;
  versao: VersaoAgente;
  anterior: VersaoAgente | undefined;
  admin: boolean;
}

type Aberto = "texto" | "comparacao" | undefined;

function LinhaDaVersao({ papel, versao, anterior, admin }: PropsDaLinha) {
  const [aberto, setAberto] = useState<Aberto>(undefined);
  const alternar = (qual: Aberto) => setAberto(aberto === qual ? undefined : qual);
  return (
    <li className="space-y-1.5 py-2">
      <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
        <span className="font-medium tabular-nums">Versão {versao.numero}</span>
        <span className="text-xs text-muted-foreground">{STATUS_DA_VERSAO[versao.status]}</span>
        <span className="flex-1 text-xs text-muted-foreground tabular-nums">{autoria(versao)}</span>
        {anterior !== undefined && (
          <Button
            variante="fantasma"
            className="h-7 px-2"
            aria-expanded={aberto === "comparacao"}
            onClick={() => alternar("comparacao")}
          >
            {aberto === "comparacao" ? "Fechar comparação" : "Comparar com a anterior"}
          </Button>
        )}
        <Button variante="fantasma" className="h-7 px-2" onClick={() => alternar("texto")}>
          {aberto === "texto" ? "Esconder texto" : `Ver texto da versão ${versao.numero}`}
        </Button>
      </div>
      {aberto === "texto" && <TextoDaVersao versao={versao} />}
      {aberto === "comparacao" && anterior !== undefined && (
        <Comparacao anterior={anterior} versao={versao} />
      )}
      {admin && versao.status === "superada" && <Reverter papel={papel} numero={versao.numero} />}
    </li>
  );
}

function Reverter({ papel, numero }: { papel: ChaveDoAgente; numero: number }) {
  const [confirmando, setConfirmando] = useState(false);
  const reverter = useReverter(papel);
  if (!confirmando) {
    return (
      <Button variante="contorno" className="h-8" onClick={() => setConfirmando(true)}>
        Voltar para a versão {numero}
      </Button>
    );
  }
  return (
    <div role="group" aria-label={`Confirmar volta à versão ${numero}`} className="space-y-2">
      <p className="text-sm">
        O rascunho atual, se houver, será descartado e a versão {numero} volta a atender na hora,
        como uma versão nova.
      </p>
      <div className="flex flex-wrap gap-2">
        <Button
          className="h-8"
          disabled={reverter.isPending}
          onClick={() => reverter.mutate(numero, { onSuccess: () => setConfirmando(false) })}
        >
          {reverter.isPending ? "Voltando…" : `Confirmar volta à versão ${numero}`}
        </Button>
        <Button variante="fantasma" className="h-8" onClick={() => setConfirmando(false)}>
          Cancelar
        </Button>
      </div>
      {reverter.isError && (
        <p role="alert" className="text-xs text-destructive">
          {mensagemDoErro(reverter.error, {
            padrao: "Não foi possível voltar para essa versão. Tente de novo.",
          })}
        </p>
      )}
    </div>
  );
}
