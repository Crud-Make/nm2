import { useNavigate } from "@tanstack/react-router";

import { Button } from "@/ui/button";

import { useMinuta, type Minuta, type Modo } from "../api/minutas";
import { formatarDataHora, modoDe, NOMES_DO_MODO } from "../formatacao";
import { Grupo } from "./opcoes-da-geracao";

const MODOS: { valor: Modo; rotulo: string; frase: string }[] = [
  {
    valor: "minuta",
    rotulo: NOMES_DO_MODO.minuta,
    frase: "Escreve a peça para revisar no editor",
  },
  {
    valor: "chat",
    rotulo: NOMES_DO_MODO.chat,
    frase: "Conversa sobre o caso, sem documento",
  },
  {
    valor: "analise",
    rotulo: NOMES_DO_MODO.analise,
    frase: "Parecer com riscos, prazos e próximos passos",
  },
];

// Minuta | Chat | Análise na caixa do pedido (spec 056, item 6)
export function EscolhaDoModo({
  valor,
  aoMudar,
}: {
  valor: Modo;
  aoMudar: (modo: Modo) => void;
}) {
  return (
    <Grupo
      nome="modo"
      legenda="O que pedir"
      opcoes={MODOS}
      atual={valor}
      aoMudar={aoMudar}
    />
  );
}

// na lista, só Chat e Análise ganham a marca; a minuta é o caso comum
export function MarcaDoModo({ minuta }: { minuta: Minuta }) {
  const modo = modoDe(minuta);
  if (modo === "minuta") return null;
  return (
    <span className="ml-2 text-xs text-muted-foreground">
      {NOMES_DO_MODO[modo]}
    </span>
  );
}

const ORIGEM: Record<Modo, string> = {
  minuta: "minuta",
  chat: "conversa",
  analise: "análise",
};

// "Veio de: conversa/análise de …" pelo origemId; a origem que a pessoa não vê não aparece
export function VeioDe({ origemId }: { origemId: string }) {
  const origem = useMinuta(origemId);
  if (!origem.isSuccess) return null;
  return (
    <p className="truncate text-xs text-muted-foreground">
      Veio de: {ORIGEM[modoDe(origem.data)]} “{origem.data.titulo}”, de{" "}
      <span className="tabular-nums">
        {formatarDataHora(origem.data.criadaEm)}
      </span>
    </p>
  );
}

// abre a caixa do cliente no modo Minuta com os documentos, o modelo e esta conversa ou análise
export function GerarMinutaComOrigem({ minuta }: { minuta: Minuta }) {
  const modo = modoDe(minuta);
  if (modo === "minuta" || minuta.estado === "descartada") return null;
  return (
    <BotaoDaOrigem minuta={minuta}>
      {modo === "chat"
        ? "Gerar minuta com esta conversa"
        : "Gerar minuta com esta análise"}
    </BotaoDaOrigem>
  );
}

function BotaoDaOrigem({
  minuta,
  children,
}: {
  minuta: Minuta;
  children: string;
}) {
  const navegar = useNavigate();
  const busca = new URLSearchParams({
    contato: minuta.contatoId,
    origem: minuta.id,
  });
  return (
    <Button
      variante="contorno"
      className="h-8"
      onClick={() => void navegar({ href: `/minutonm?${busca.toString()}` })}
    >
      {children}
    </Button>
  );
}
