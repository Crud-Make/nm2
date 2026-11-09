import { useState } from "react";

import { Button } from "@/ui/button";
import { EstadoVazio } from "@/ui/estado";

import type { CardPainel } from "../../api/paineis";
import type { DonoVisualizacao, Visualizacao } from "../../api/visualizacoes";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { Salvar } from "../visualizacoes/barra-de-ferramentas";
import { ConstrutorDeFiltro } from "../visualizacoes/filtro/construtor-de-filtro";
import { Flutuante } from "../visualizacoes/flutuante";
import type { DadosDoNo } from "../visualizacoes/use-dados-do-no";
import type { Rascunho } from "../visualizacoes/use-rascunho";
import { AcoesDoCard } from "./acoes-do-card";
import { CardDoPainel } from "./card-do-painel";
import { filtroCompleto, guardar, MAXIMO_DE_CARDS, tiposParaNovo } from "./cards";
import { EditorDoCard } from "./editor-do-card";
import { CLASSE_DA_GRADE } from "./moldura";

interface Props {
  dono: DonoVisualizacao;
  vis: Visualizacao;
  rascunho: Rascunho;
  dados: DadosDoNo;
  aoAbrirTarefa: (id: string) => void;
  // a tela cheia de editar o layout (055-I2) mora numa rota própria
  aoEditarLayout?: (visId: string) => void;
}

interface Edicao {
  editando: boolean;
  cards: CardPainel[];
  mudarCards: (cards: CardPainel[]) => void;
}

// cards e filtro global mudam o rascunho, como as ferramentas da Lista; salvar grava a visualização
export function PainelDaVisualizacao(p: Props) {
  const [editando, setEditando] = useState(false);
  const { config } = p.rascunho;
  const cards = config.cards ?? [];
  const edicao: Edicao = {
    editando: p.vis.podeEditar && editando,
    cards,
    mudarCards: (novos) => p.rascunho.mudar({ ...config, cards: novos }),
  };
  return (
    <>
      <div role="toolbar" aria-label="Ferramentas do painel" className="flex flex-col gap-1">
        <div className="flex flex-wrap items-center gap-1">
          <FiltroGlobal {...p} />
          {p.vis.podeEditar && (
            <Button
              variante="fantasma"
              className="h-8"
              aria-pressed={editando}
              onClick={() => setEditando(!editando)}
            >
              {editando ? "Concluir edição" : "Editar painel"}
            </Button>
          )}
          {edicao.editando && cards.length < MAXIMO_DE_CARDS && <NovoCard {...p} {...edicao} />}
          {p.vis.podeEditar && <EditarLayout visId={p.vis.id} aoEditar={p.aoEditarLayout} />}
          <Salvar vis={p.vis} rascunho={p.rascunho} />
        </div>
        <ErroPerto texto={mensagemDoErro(p.rascunho.editar.error)} />
      </div>
      <Grade {...p} {...edicao} />
    </>
  );
}

function EditarLayout({ visId, aoEditar }: { visId: string; aoEditar?: (visId: string) => void }) {
  if (aoEditar === undefined) return null;
  return (
    <Button variante="fantasma" className="h-8" onClick={() => aoEditar(visId)}>
      Editar layout em tela cheia
    </Button>
  );
}

function FiltroGlobal({ dono, dados, rascunho }: Props) {
  const { config } = rascunho;
  const condicoes = config.filtroGlobal?.condicoes.length ?? 0;
  return (
    <Flutuante
      titulo="Filtro do painel"
      largura="w-[36rem] max-w-[90vw]"
      ativo={condicoes > 0}
      rotulo={condicoes > 0 ? `Filtro · ${condicoes}` : "Filtro"}
    >
      {() => (
        <ConstrutorDeFiltro
          dono={dono}
          filtros={config.filtroGlobal ?? { ligacao: "e", condicoes: [] }}
          dados={dados}
          aoMudar={(f) => rascunho.mudar({ ...config, filtroGlobal: f })}
        />
      )}
    </Flutuante>
  );
}

interface NovoCardProps {
  dono: DonoVisualizacao;
  dados: DadosDoNo;
  cards: CardPainel[];
  mudarCards: (cards: CardPainel[]) => void;
}

// a discussão sai das opções quando o painel já tem uma (o servidor recusa a segunda)
export function NovoCard({ dono, dados, cards, mudarCards }: NovoCardProps) {
  return (
    <Flutuante titulo="Novo card" rotulo="+ Card" largura="w-[36rem] max-w-[90vw]">
      {(fechar) => (
        <EditorDoCard
          dono={dono}
          dados={dados}
          tipos={tiposParaNovo(cards)}
          aoGuardar={(c) => {
            mudarCards(guardar(cards, c));
            fechar();
          }}
        />
      )}
    </Flutuante>
  );
}

function Grade(p: Props & Edicao) {
  const filtroGlobal = filtroCompleto(p.rascunho.config.filtroGlobal);
  if (p.cards.length === 0) {
    return (
      <EstadoVazio titulo="Nenhum card neste painel">
        {p.vis.podeEditar ? "Em Editar painel, ponha o primeiro card." : undefined}
      </EstadoVazio>
    );
  }
  return (
    <div className={CLASSE_DA_GRADE}>
      {p.cards.map((c) => (
        <CardDoPainel
          key={c.id}
          card={c}
          visId={p.vis.id}
          dono={p.dono}
          filtroGlobal={filtroGlobal}
          aoAbrirTarefa={p.aoAbrirTarefa}
          edicao={
            p.editando && (
              <AcoesDoCard
                card={c}
                cards={p.cards}
                dono={p.dono}
                dados={p.dados}
                aoMudar={p.mudarCards}
              />
            )
          }
        />
      ))}
    </div>
  );
}
