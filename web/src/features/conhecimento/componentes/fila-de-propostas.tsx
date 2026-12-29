import { useState } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { usePropostas, type Proposta } from "../api/propostas";
import { dia, diaDoMomento } from "../formatacao";
import { RevisarProposta } from "./revisar-proposta";

const ESTADOS: Record<Proposta["estado"], string> = {
  proposta: "Espera sua decisão",
  aprovada: "Vale para todo o escritório",
  recusada: "Recusada",
  substituida: "Substituída, não responde mais",
  vencida: "Venceu, o Caco parou de responder com isto",
};

// só a direção vê: o que a equipe ensinou ao Caco e espera decisão, e o que venceu
export function FilaDePropostas() {
  const [historico, setHistorico] = useState(false);
  const fila = usePropostas(false);
  const pendentes = fila.data?.length ?? 0;
  return (
    <section className="space-y-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 className="text-sm font-semibold">
          Propostas para o Caco
          {pendentes > 0 && <span className="tabular-nums"> ({pendentes})</span>}
        </h2>
        <Button
          variante="fantasma"
          aria-expanded={historico}
          onClick={() => setHistorico((h) => !h)}
        >
          {historico ? "Esconder histórico" : "Ver histórico"}
        </Button>
      </div>
      <Lista
        historico={false}
        vazio="Nenhuma proposta espera sua decisão"
        explicacao="Quando alguém da equipe corrigir o Caco e disser a resposta certa, ela aparece aqui."
      />
      {historico && (
        <Lista
          historico
          vazio="Nada decidido ainda"
          explicacao="O que você aprovar, recusar ou trocar fica registrado aqui."
        />
      )}
    </section>
  );
}

interface PropsDaLista {
  historico: boolean;
  vazio: string;
  explicacao: string;
}

function Lista({ historico, vazio, explicacao }: PropsDaLista) {
  const consulta = usePropostas(historico);
  if (consulta.isPending)
    return (
      <Carregando rotulo={historico ? "Lendo o histórico" : "Lendo as propostas"}>
        <Esqueleto className="h-16 w-full" />
      </Carregando>
    );
  if (consulta.isLoadingError)
    return (
      <EstadoErro
        mensagem={
          historico
            ? "Não foi possível ler o histórico."
            : "Não foi possível ler as propostas da equipe."
        }
        aoTentar={() => void consulta.refetch()}
      />
    );
  return (
    <>
      <AvisoDeFalha consulta={consulta} />
      {consulta.data.length === 0 ? (
        <EstadoVazio titulo={vazio}>{explicacao}</EstadoVazio>
      ) : (
        <ul aria-label={historico ? "Histórico" : "Propostas"} className="divide-y border-y">
          {consulta.data.map((p) => (
            <Linha key={p.id} proposta={p} />
          ))}
        </ul>
      )}
    </>
  );
}

function Linha({ proposta: p }: { proposta: Proposta }) {
  const [revisando, setRevisando] = useState(false);
  const decidir = p.estado === "proposta" || p.estado === "vencida";
  return (
    <li className="py-3">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0 flex-1 space-y-1">
          <p className="text-sm font-medium break-words">{p.pergunta}</p>
          <p className="text-sm break-words whitespace-pre-line">
            {p.resposta ?? p.respostaSugerida}
          </p>
          {p.respostaDada !== undefined && (
            <p className="line-clamp-3 text-xs break-words text-muted-foreground">
              O Caco tinha dito: {p.respostaDada}
            </p>
          )}
          <p className="text-xs text-muted-foreground">{rodape(p)}</p>
        </div>
        {decidir && !revisando && (
          <Button
            variante="contorno"
            aria-label={`${p.estado === "vencida" ? "Renovar" : "Revisar"}: ${p.pergunta}`}
            onClick={() => setRevisando(true)}
          >
            {p.estado === "vencida" ? "Renovar" : "Revisar"}
          </Button>
        )}
      </div>
      {revisando && <RevisarProposta proposta={p} aoFechar={() => setRevisando(false)} />}
    </li>
  );
}

function rodape(p: Proposta): string {
  return [
    ESTADOS[p.estado],
    p.autores.length > 0 && `ensinado por ${p.autores.join(", ")} em ${diaDoMomento(p.criadaEm)}`,
    p.decididaPor !== undefined &&
      p.decididaEm !== undefined &&
      `decidido por ${p.decididaPor} em ${diaDoMomento(p.decididaEm)}`,
    p.valeAte !== undefined && `${p.estado === "vencida" ? "valeu" : "vale"} até ${dia(p.valeAte)}`,
    p.motivo !== undefined && `motivo: ${p.motivo}`,
  ]
    .filter(Boolean)
    .join(" · ");
}
