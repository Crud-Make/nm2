import type { ReactNode } from "react";

import type { CardPainel, FiltrosVisualizacao } from "../../api/paineis";
import type { DonoVisualizacao } from "../../api/visualizacoes";
import { CardConsultado } from "./card-consultado";
import { CardDiscussao } from "./card-discussao";
import { CardResumo } from "./card-resumo";
import { Moldura } from "./moldura";

interface Props {
  card: CardPainel;
  visId: string;
  dono: DonoVisualizacao;
  filtroGlobal: FiltrosVisualizacao | undefined;
  edicao?: ReactNode;
  aoAbrirTarefa: (id: string) => void;
}

// texto e link são da tela; o resumo e a discussão têm rotas próprias; o resto vem da consulta-card
export function CardDoPainel(p: Props) {
  const { card, edicao } = p;
  switch (card.tipo) {
    case "texto":
      return (
        <Moldura card={card} edicao={edicao}>
          <p className="text-[13px] whitespace-pre-line text-texto-2">{card.texto}</p>
        </Moldura>
      );
    case "link":
      return (
        <Moldura card={card} edicao={edicao}>
          <a
            href={card.url}
            target="_blank"
            rel="noopener noreferrer"
            className="text-[13px] text-canal-acento-texto underline-offset-2 hover:underline"
          >
            {card.rotulo}
          </a>
          <p className="truncate text-xs text-muted-foreground">{hostDe(card.url)}</p>
        </Moldura>
      );
    case "resumo_ia":
      return <CardResumo card={card} visId={p.visId} edicao={edicao} />;
    case "discussao":
      return <CardDiscussao card={card} visId={p.visId} edicao={edicao} />;
    default:
      return <CardConsultado {...p} card={card} />;
  }
}

function hostDe(url: string) {
  try {
    return new URL(url).host;
  } catch {
    return url;
  }
}
