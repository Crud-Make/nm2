import { useState } from "react";

import { Button } from "@/ui/button";

import type { CardPainel, TipoCard } from "../../api/paineis";
import type { DonoVisualizacao } from "../../api/visualizacoes";
import { ErroPerto } from "../erro-perto";
import { ConstrutorDeFiltro } from "../visualizacoes/filtro/construtor-de-filtro";
import type { DadosDoNo } from "../visualizacoes/use-dados-do-no";
import { CamposDoCard } from "./campos-do-card";
import { alturaDe, cardValido, novoCard, ROTULO_DO_CARD, TIPOS_DE_CARD } from "./cards";
import { CLASSE_DO_CAMPO, Escolha } from "./escolha";

interface Props {
  // sem card, é um novo
  inicial?: CardPainel;
  dono: DonoVisualizacao;
  dados: DadosDoNo;
  // os tipos que o card novo pode ter (a discussão só uma vez por painel); padrão: todos
  tipos?: readonly TipoCard[];
  aoGuardar: (c: CardPainel) => void;
}

const LARGURAS = [
  ["1", "1 coluna"],
  ["2", "2 colunas"],
  ["3", "3 colunas"],
  ["4", "4 colunas"],
] as const;

const ALTURAS = [
  ["1", "1 linha"],
  ["2", "2 linhas"],
  ["3", "3 linhas"],
] as const;

// trocar o tipo recomeça o card no padrão dele, com o mesmo id
function trocarTipo(card: CardPainel, tipo: TipoCard): CardPainel {
  const titulo = card.titulo === ROTULO_DO_CARD[card.tipo] ? ROTULO_DO_CARD[tipo] : card.titulo;
  return { ...novoCard(tipo), id: card.id, titulo };
}

export function EditorDoCard({ inicial, dono, dados, tipos = TIPOS_DE_CARD, aoGuardar }: Props) {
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
      <Cabecalho card={card} tipos={inicial === undefined ? tipos : undefined} aoMudar={setCard} />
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
  // só o card novo escolhe o tipo
  tipos: readonly TipoCard[] | undefined;
  aoMudar: (c: CardPainel) => void;
}

function Cabecalho({ card, tipos, aoMudar }: CabecalhoProps) {
  return (
    <div className="flex flex-wrap gap-2">
      {tipos && (
        <Escolha
          rotulo="Tipo"
          valor={card.tipo}
          opcoes={tipos.map((t) => [t, ROTULO_DO_CARD[t]] as const)}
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
      <Tamanho card={card} aoMudar={aoMudar} />
    </div>
  );
}

// largura em colunas e altura em linhas da grade; o editor do card e a tela de editar o layout usam
export function Tamanho({ card, aoMudar }: { card: CardPainel; aoMudar: (c: CardPainel) => void }) {
  return (
    <>
      <Escolha
        rotulo="Largura"
        valor={String(card.largura)}
        opcoes={LARGURAS}
        aoMudar={(l) => aoMudar({ ...card, largura: Number(l) })}
      />
      <Escolha
        rotulo="Altura"
        valor={String(alturaDe(card))}
        opcoes={ALTURAS}
        aoMudar={(a) => aoMudar({ ...card, altura: Number(a) })}
      />
    </>
  );
}

interface FiltroProps {
  card: CardPainel;
  dono: DonoVisualizacao;
  dados: DadosDoNo;
  aoMudar: (c: CardPainel) => void;
}

type ComFiltro = Extract<CardPainel, { filtro?: unknown }>;

// texto, link, resumo, discussão, sprints e metas não filtram tarefas
const temFiltro = (c: CardPainel): c is ComFiltro =>
  !["texto", "link", "resumo_ia", "discussao", "sprint", "metas"].includes(c.tipo);

function FiltroDoCard({ card, dono, dados, aoMudar }: FiltroProps) {
  if (!temFiltro(card)) return null;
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
