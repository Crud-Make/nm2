import { Button } from "@/ui/button";

import type { ConfigVisualizacao, DonoVisualizacao, Visualizacao } from "../../api/visualizacoes";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { agrupamentoDe, colunasDe, normalizar } from "./config";
import { Agrupar, ROTULO_DO_AGRUPAMENTO, Subtarefas } from "./ferramentas/agrupar";
import { EditorDoCartao } from "./ferramentas/cartao";
import { EditorDeColunas } from "./ferramentas/colunas";
import { Ordenar } from "./ferramentas/ordenar";
import { ConstrutorDeFiltro } from "./filtro/construtor-de-filtro";
import { Flutuante } from "./flutuante";
import type { DadosDoNo } from "./use-dados-do-no";
import type { Rascunho } from "./use-rascunho";

interface Props {
  dono: DonoVisualizacao;
  vis: Visualizacao;
  rascunho: Rascunho;
  dados: DadosDoNo;
}

function rotuloDoGrupo(config: ConfigVisualizacao, dados: DadosDoNo) {
  const a = agrupamentoDe(config);
  if (a.tipo !== "campo") return ROTULO_DO_AGRUPAMENTO[a.tipo];
  return dados.campos.find((c) => c.id === a.campoId)?.nome ?? "Campo";
}

export function BarraDeFerramentas({ dono, vis, rascunho, dados }: Props) {
  const config = normalizar(rascunho.config);
  const { mudar } = rascunho;
  return (
    <div role="toolbar" aria-label="Ferramentas da visualização" className="flex flex-col gap-1">
      <div className="flex flex-wrap items-center gap-1">
        <Ajustes dono={dono} config={config} dados={dados} aoMudar={mudar} />
        <Exibicao vis={vis} config={config} dados={dados} aoMudar={mudar} />
        <label className="ml-2 flex items-center gap-2 text-[13px] text-texto-2">
          <input
            type="checkbox"
            checked={config.incluirFechadas ?? false}
            onChange={(e) => mudar({ ...config, incluirFechadas: e.target.checked })}
          />
          Incluir fechadas
        </label>
        <Salvar vis={vis} rascunho={rascunho} />
      </div>
      <ErroPerto texto={mensagemDoErro(rascunho.editar.error)} />
    </div>
  );
}

interface AjustesProps {
  dono: DonoVisualizacao;
  config: ConfigVisualizacao;
  dados: DadosDoNo;
  aoMudar: (c: ConfigVisualizacao) => void;
}

function Ajustes({ dono, config, dados, aoMudar }: AjustesProps) {
  const condicoes = config.filtros?.condicoes.length ?? 0;
  const ordens = config.ordenarPor?.length ?? 0;
  return (
    <>
      <Flutuante
        titulo="Filtro"
        largura="w-[36rem] max-w-[90vw]"
        ativo={condicoes > 0}
        rotulo={condicoes > 0 ? `Filtro · ${condicoes}` : "Filtro"}
      >
        {() => (
          <ConstrutorDeFiltro
            dono={dono}
            filtros={config.filtros ?? { ligacao: "e", condicoes: [] }}
            dados={dados}
            aoMudar={(filtros) => aoMudar({ ...config, filtros })}
          />
        )}
      </Flutuante>
      <Flutuante titulo="Agrupar" rotulo={`Agrupar: ${rotuloDoGrupo(config, dados)}`}>
        {() => <Agrupar config={config} campos={dados.campos} aoMudar={aoMudar} />}
      </Flutuante>
      <Flutuante
        titulo="Ordenar"
        ativo={ordens > 0}
        rotulo={ordens > 0 ? `Ordenar · ${ordens}` : "Ordenar"}
      >
        {() => <Ordenar config={config} campos={dados.campos} aoMudar={aoMudar} />}
      </Flutuante>
      <Flutuante titulo="Subtarefas" rotulo="Subtarefas">
        {() => <Subtarefas config={config} aoMudar={aoMudar} />}
      </Flutuante>
    </>
  );
}

interface ExibicaoProps {
  vis: Visualizacao;
  config: ConfigVisualizacao;
  dados: DadosDoNo;
  aoMudar: (c: ConfigVisualizacao) => void;
}

// a Lista escolhe as colunas; o Quadro, o cartão
function Exibicao({ vis, config, dados, aoMudar }: ExibicaoProps) {
  if (vis.tipo === "quadro") {
    return (
      <Flutuante titulo="Cartão" rotulo="Cartão">
        {() => <EditorDoCartao config={config} campos={dados.campos} aoMudar={aoMudar} />}
      </Flutuante>
    );
  }
  return (
    <Flutuante titulo="Colunas" rotulo="Colunas" largura="w-96">
      {() => (
        <EditorDeColunas
          colunas={colunasDe(config)}
          campos={dados.campos}
          maximo={30}
          comLargura
          aoMudar={(colunas) => aoMudar({ ...config, colunas })}
        />
      )}
    </Flutuante>
  );
}

export function Salvar({ vis, rascunho }: { vis: Visualizacao; rascunho: Rascunho }) {
  if (rascunho.sozinho) {
    if (!rascunho.editar.isPending) return null;
    return <span className="ml-auto text-xs text-muted-foreground">Salvando…</span>;
  }
  if (!rascunho.mudou) return null;
  return (
    <span className="ml-auto flex items-center gap-1">
      {!vis.podeEditar && (
        <span className="text-xs text-muted-foreground">Mudanças só nesta tela</span>
      )}
      <Button variante="fantasma" className="h-8" onClick={rascunho.descartar}>
        Descartar mudanças
      </Button>
      {vis.podeEditar && (
        <Button className="h-8" disabled={rascunho.editar.isPending} onClick={rascunho.salvar}>
          Salvar visualização
        </Button>
      )}
    </span>
  );
}
