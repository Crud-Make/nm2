import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";
import { Label } from "@/ui/label";

import { usePainel, type PainelMinutas } from "../api/painel";
import { detalheDoErro } from "../api/problema";
import { mesCorrente, rotuloDoMes, somarMes } from "../formatacao-do-painel";
import { TabelaPorAdvogado, TotalDoMes, UsoDoPlano } from "./numeros-do-painel";

interface Props {
  // gestor e admin veem todos e filtram por pessoa; o atendente, só a própria linha
  gestor: boolean;
  aoPedirMinuta: () => void;
}

// aba Painel do MinutoNM: uso do mês por advogado (spec 056-G, item 28)
export function TelaDoPainel({ gestor, aoPedirMinuta }: Props) {
  // sem mês escolhido, o servidor usa o corrente e diz qual é
  const [mesEscolhido, setMes] = useState<string | undefined>(undefined);
  const [pessoa, setPessoa] = useState("");
  const todos = usePainel(mesEscolhido);
  const consulta = usePainel(mesEscolhido, pessoa === "" ? undefined : pessoa);
  const mes = mesEscolhido ?? todos.data?.mes ?? mesCorrente();
  const mudarMes = (delta: number) => {
    setMes(somarMes(mes, delta));
    setPessoa("");
  };
  return (
    <section aria-labelledby="titulo-painel" className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2 id="titulo-painel" className="text-sm font-semibold">
          Uso em {rotuloDoMes(mes)}
        </h2>
        <div className="flex gap-2">
          <Button
            variante="contorno"
            className="h-8"
            onClick={() => mudarMes(-1)}
          >
            Mês anterior
          </Button>
          <Button
            variante="contorno"
            className="h-8"
            disabled={mes >= mesCorrente()}
            onClick={() => mudarMes(1)}
          >
            Próximo mês
          </Button>
        </div>
      </div>
      {gestor && todos.isSuccess && todos.data.advogados.length > 0 && (
        <FiltroDePessoa
          painel={todos.data}
          valor={pessoa}
          aoMudar={setPessoa}
        />
      )}
      <ConteudoDoMes
        consulta={consulta}
        gestor={gestor}
        aoPedirMinuta={aoPedirMinuta}
      />
    </section>
  );
}

interface PropsDoFiltro {
  painel: PainelMinutas;
  valor: string;
  aoMudar: (advogadoId: string) => void;
}

function FiltroDePessoa({ painel, valor, aoMudar }: PropsDoFiltro) {
  return (
    <div className="max-w-xs space-y-1">
      <Label htmlFor="pessoa-do-painel">Advogado</Label>
      <select
        id="pessoa-do-painel"
        className="h-8 w-full rounded-md border border-input bg-card px-2.5 text-sm"
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
      >
        <option value="">Todos do escritório</option>
        {painel.advogados.map((a) => (
          <option key={a.advogadoId} value={a.advogadoId}>
            {a.nome}
          </option>
        ))}
      </select>
    </div>
  );
}

interface PropsDoConteudo {
  consulta: ReturnType<typeof usePainel>;
  gestor: boolean;
  aoPedirMinuta: () => void;
}

function ConteudoDoMes({ consulta, gestor, aoPedirMinuta }: PropsDoConteudo) {
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo o uso do mês">
        <Esqueleto className="h-24 w-full" />
        <Esqueleto className="mt-4 h-32 w-full" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem={
          detalheDoErro(consulta.error) ?? "Não foi possível ler o uso do mês."
        }
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const { total, advogados, planoReferencia } = consulta.data;
  if (advogados.length === 0) {
    return (
      <div className="space-y-3 text-center">
        <EstadoVazio titulo="Nenhuma minuta neste mês">
          {gestor
            ? "Ninguém do escritório pediu minuta, chat, análise ou revisão no mês."
            : "Você não pediu minuta, chat, análise ou revisão no mês."}
        </EstadoVazio>
        <Button onClick={aoPedirMinuta}>Pedir minuta</Button>
      </div>
    );
  }
  return (
    <div className="space-y-4">
      <TotalDoMes total={total} />
      <UsoDoPlano minutas={total.minutas} plano={planoReferencia} />
      <TabelaPorAdvogado advogados={advogados} />
    </div>
  );
}
