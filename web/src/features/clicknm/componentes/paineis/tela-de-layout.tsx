import { useEffect } from "react";

import { Button } from "@/ui/button";
import { EstadoErro, EstadoVazio } from "@/ui/estado";

import type { CardPainel } from "../../api/paineis";
import type { Visualizacao } from "../../api/visualizacoes";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import type { Aberto } from "../no-aberto";
import { configDaConsulta } from "../visualizacoes/config";
import { useDadosDoNo, type DadosDoNo } from "../visualizacoes/use-dados-do-no";
import { useRascunho, type Rascunho } from "../visualizacoes/use-rascunho";
import { AcoesDoCard } from "./acoes-do-card";
import { guardar, MAXIMO_DE_CARDS, ROTULO_DO_CARD } from "./cards";
import { Tamanho } from "./editor-do-card";
import { CLASSE_DA_GRADE, Moldura } from "./moldura";
import { NovoCard } from "./painel-da-visualizacao";
import { abertoDe, usePainelPorId } from "./use-painel-por-id";

type AoIr = (aberto: Aberto, visId: string) => void;

// /clicknm/paineis/<id>: o link do aviso painel_mencao; acha o nó do painel e abre ele lá
export function AbrirPainel({ visId, aoAchar }: { visId: string; aoAchar: AoIr }) {
  const painel = usePainelPorId(visId);
  const vis = painel.estado === "achado" ? painel.vis : undefined;
  useEffect(() => {
    if (vis !== undefined) aoAchar(abertoDe(vis), vis.id);
  }, [vis, aoAchar]);
  if (painel.estado === "nenhum") return <NaoAchado falhou={painel.falhou} />;
  return <p className="p-6 text-sm text-muted-foreground">Abrindo o painel…</p>;
}

function NaoAchado({ falhou }: { falhou: boolean }) {
  return (
    <p role="alert" className="p-6 text-sm text-destructive">
      {falhou
        ? "Não foi possível abrir o painel. Recarregue a página para tentar de novo."
        : "Este painel não existe mais ou você não tem acesso a ele."}
    </p>
  );
}

// a tela cheia de editar o layout (055-I2): a grade sem os dados, só título e tipo de cada card
export function EditarLayoutDoPainel({ visId, aoSair }: { visId: string; aoSair: AoIr }) {
  const painel = usePainelPorId(visId);
  if (painel.estado === "nenhum") return <NaoAchado falhou={painel.falhou} />;
  if (painel.estado === "procurando") {
    return <p className="p-6 text-sm text-muted-foreground">Abrindo o painel…</p>;
  }
  const sair = () => aoSair(abertoDe(painel.vis), painel.vis.id);
  if (!painel.vis.podeEditar) {
    return (
      <div className="p-6">
        <EstadoErro
          mensagem="Você não pode editar o layout deste painel."
          aoTentar={sair}
          rotuloDaAcao="Voltar ao painel"
        />
      </div>
    );
  }
  return <TelaDeLayout vis={painel.vis} aoSair={sair} />;
}

function TelaDeLayout({ vis, aoSair }: { vis: Visualizacao; aoSair: () => void }) {
  const rascunho = useRascunho(vis);
  const dados = useDadosDoNo(vis.dono);
  const cards = rascunho.config.cards ?? [];
  const mudarCards = (novos: CardPainel[]) => rascunho.mudar({ ...rascunho.config, cards: novos });
  return (
    <section aria-label={`Layout de ${vis.nome}`} className="flex flex-col gap-3 p-4">
      <header className="flex flex-wrap items-center gap-2">
        <h1 className="flex-1 text-[15px] font-semibold">Layout de {vis.nome}</h1>
        {cards.length < MAXIMO_DE_CARDS && (
          <NovoCard dono={vis.dono} dados={dados} cards={cards} mudarCards={mudarCards} />
        )}
        <Saida rascunho={rascunho} vis={vis} aoSair={aoSair} />
      </header>
      <ErroPerto texto={mensagemDoErro(rascunho.editar.error)} />
      <GradeSemDados cards={cards} vis={vis} dados={dados} aoMudar={mudarCards} />
    </section>
  );
}

// com mudança, sair pede salvar ou largar; sem mudança, só volta
function Saida({
  rascunho,
  vis,
  aoSair,
}: {
  rascunho: Rascunho;
  vis: Visualizacao;
  aoSair: () => void;
}) {
  if (!rascunho.mudou) {
    return (
      <Button className="h-8" onClick={aoSair}>
        Sair
      </Button>
    );
  }
  const salvarESair = () =>
    rascunho.editar.mutate(
      { id: vis.id, config: configDaConsulta(rascunho.config) },
      { onSuccess: aoSair },
    );
  return (
    <>
      <Button variante="fantasma" className="h-8" onClick={aoSair}>
        Sair sem salvar
      </Button>
      <Button className="h-8" disabled={rascunho.editar.isPending} onClick={salvarESair}>
        {rascunho.editar.isPending ? "Salvando…" : "Salvar e sair"}
      </Button>
    </>
  );
}

interface GradeProps {
  cards: CardPainel[];
  vis: Visualizacao;
  dados: DadosDoNo;
  aoMudar: (cards: CardPainel[]) => void;
}

function GradeSemDados({ cards, vis, dados, aoMudar }: GradeProps) {
  if (cards.length === 0)
    return <EstadoVazio titulo="Nenhum card neste painel. Ponha o primeiro em + Card." />;
  return (
    <div className={CLASSE_DA_GRADE}>
      {cards.map((c) => (
        <Moldura
          key={c.id}
          card={c}
          edicao={
            <AcoesDoCard card={c} cards={cards} dono={vis.dono} dados={dados} aoMudar={aoMudar} />
          }
        >
          <div className="flex h-full flex-col gap-2">
            <p className="text-xs text-texto-2">{ROTULO_DO_CARD[c.tipo]}</p>
            <div className="mt-auto flex flex-wrap gap-2">
              <Tamanho card={c} aoMudar={(novo) => aoMudar(guardar(cards, novo))} />
            </div>
          </div>
        </Moldura>
      ))}
    </div>
  );
}
