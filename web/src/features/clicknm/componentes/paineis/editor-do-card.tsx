import { useState } from "react";

import { Button } from "@/ui/button";

import type { CardPainel, TipoCard } from "../../api/paineis";
import type { DonoVisualizacao } from "../../api/visualizacoes";
import { ErroPerto } from "../erro-perto";
import { ConstrutorDeFiltro } from "../visualizacoes/filtro/construtor-de-filtro";
import type { DadosDoNo } from "../visualizacoes/use-dados-do-no";
import { CamposDoCard } from "./campos-do-card";
import { cardValido, novoCard, ROTULO_DO_CARD, TIPOS_DE_CARD } from "./cards";
import { CLASSE_DO_CAMPO, Escolha } from "./escolha";

interface Props {
  // sem card, é um novo
  inicial?: CardPainel;
  dono: DonoVisualizacao;
  dados: DadosDoNo;
  aoGuardar: (c: CardPainel) => void;
}

const LARGURAS = [
  ["1", "1 coluna"],
  ["2", "2 colunas"],
  ["3", "3 colunas"],
  ["4", "4 colunas"],
] as const;

const TIPOS = TIPOS_DE_CARD.map((t) => [t, ROTULO_DO_CARD[t]] as const);

// trocar o tipo recomeça o card no padrão dele, com o mesmo id
function trocarTipo(card: CardPainel, tipo: TipoCard): CardPainel {
  const titulo = card.titulo === ROTULO_DO_CARD[card.tipo] ? ROTULO_DO_CARD[tipo] : card.titulo;
  return { ...novoCard(tipo), id: card.id, titulo };
}

export function EditorDoCard({ inicial, dono, dados, aoGuardar }: Props) {
  const [card, setCard] = useState<CardPainel>(() => inicial ?? novoCard("contador"));
  const [erro, setErro] = useState<string>();
  const guardar = () => {
    const problema = cardValido(card);
    setErro(problema);
    if (problema === undefined) aoGuardar({ ...card, titulo: card.titulo.trim() });
  };
  return (
    <form
      className="flex max-h-[70vh] flex-col gap-3 overflow-y-auto"
      onSubmit={(e) => {
        e.preventDefault();
        guardar();
      }}
    >
      <Cabecalho card={card} novo={inicial === undefined} aoMudar={setCard} />
      <CamposDoCard card={card} dados={dados} aoMudar={setCard} />
      <FiltroDoCard card={card} dono={dono} dados={dados} aoMudar={setCard} />
      <ErroPerto texto={erro} />
      <Button type="submit" className="h-8 self-start">
        {inicial === undefined ? "Adicionar card" : "Aplicar mudanças"}
      </Button>
    </form>
  );
}

interface CabecalhoProps {
  card: CardPainel;
  novo: boolean;
  aoMudar: (c: CardPainel) => void;
}

// o tipo só se escolhe no card novo
function Cabecalho({ card, novo, aoMudar }: CabecalhoProps) {
  return (
    <div className="flex flex-wrap gap-2">
      {novo && (
        <Escolha
          rotulo="Tipo"
          valor={card.tipo}
          opcoes={TIPOS}
          aoMudar={(t) => aoMudar(trocarTipo(card, t))}
        />
      )}
      <label className="flex min-w-40 flex-1 flex-col gap-1">
        <span className="text-xs text-texto-2">Título</span>
        <input
          maxLength={80}
          value={card.titulo}
          onChange={(e) => aoMudar({ ...card, titulo: e.target.value })}
          className={CLASSE_DO_CAMPO}
        />
      </label>
      <Escolha
        rotulo="Largura"
        valor={String(card.largura)}
        opcoes={LARGURAS}
        aoMudar={(l) => aoMudar({ ...card, largura: Number(l) })}
      />
    </div>
  );
}

interface FiltroProps {
  card: CardPainel;
  dono: DonoVisualizacao;
  dados: DadosDoNo;
  aoMudar: (c: CardPainel) => void;
}

function FiltroDoCard({ card, dono, dados, aoMudar }: FiltroProps) {
  // texto, link e resumo não consultam: sem filtro
  if (card.tipo === "texto" || card.tipo === "link" || card.tipo === "resumo_ia") return null;
  return (
    <fieldset className="flex flex-col gap-1">
      <legend className="mb-1 text-xs text-texto-2">Filtro do card, junto com o do painel</legend>
      <ConstrutorDeFiltro
        dono={dono}
        filtros={card.filtro ?? { ligacao: "e", condicoes: [] }}
        dados={dados}
        aoMudar={(filtro) => aoMudar({ ...card, filtro })}
      />
    </fieldset>
  );
}
