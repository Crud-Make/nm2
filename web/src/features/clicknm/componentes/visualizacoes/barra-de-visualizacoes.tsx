import { cn } from "cn";
import { useState } from "react";

import { Button } from "@/ui/button";

import {
  useCriarVisualizacao,
  type ConfigVisualizacao,
  type DonoVisualizacao,
  type TipoVisualizacao,
  type Visualizacao,
} from "../../api/visualizacoes";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { Flutuante } from "./flutuante";
import { MenuDaVisualizacao } from "./menu-da-visualizacao";

interface Props {
  dono: DonoVisualizacao;
  itens: readonly Visualizacao[];
  // sem nenhuma no nó, a barra fica só com o "+ Visualização"
  ativa: Visualizacao | undefined;
  // a config com que a nova nasce (a de "Minhas tarefas" já vem com o filtro responsável = eu)
  configDaNova?: ConfigVisualizacao;
  linkDe: (id: string) => string;
  aoEscolher: (id: string | undefined) => void;
  // para onde a tela vai depois de criar; sem ele, abre a nova aqui
  aoCriar?: (id: string) => void;
}

const ROTULO_DO_TIPO: Record<TipoVisualizacao, string> = {
  lista: "Lista",
  quadro: "Quadro",
  painel: "Painel",
  calendario: "Calendário",
  gantt: "Gantt",
  tabela: "Tabela",
};

// fixadas primeiro, como o servidor manda; o sort é estável e mantém a ordem dele no resto
const emOrdem = (itens: readonly Visualizacao[]) =>
  [...itens].sort((a, b) => Number(b.fixada) - Number(a.fixada));

export function BarraDeVisualizacoes(p: Props) {
  const { ativa } = p;
  const aoCriar = p.aoCriar ?? p.aoEscolher;
  return (
    <div className="flex flex-wrap items-center gap-1 border-b pb-1">
      <Abas {...p} />
      {ativa && (
        <Flutuante titulo={`Opções de ${ativa.nome}`} rotulo="Opções" largura="w-72">
          {() => (
            <MenuDaVisualizacao
              key={ativa.id}
              vis={ativa}
              link={p.linkDe(ativa.id)}
              aoApagar={() => p.aoEscolher(undefined)}
            />
          )}
        </Flutuante>
      )}
      <Flutuante titulo="Nova visualização" rotulo="+ Visualização" largura="w-72">
        {(fechar) => (
          <NovaVisualizacao
            dono={p.dono}
            config={p.configDaNova}
            aoCriar={(id) => {
              fechar();
              aoCriar(id);
            }}
          />
        )}
      </Flutuante>
    </div>
  );
}

function Abas(p: Props) {
  return (
    <div role="tablist" aria-label="Visualizações" className="flex flex-wrap items-center gap-1">
      {emOrdem(p.itens).map((v) => (
        <button
          key={v.id}
          type="button"
          role="tab"
          aria-selected={v.id === p.ativa?.id}
          onClick={() => p.aoEscolher(v.id)}
          className={cn(
            "flex h-8 items-center gap-1.5 rounded-md px-2 text-[13px] text-texto-2 hover:bg-pairar",
            v.id === p.ativa?.id && "bg-muted font-medium text-foreground",
          )}
        >
          {v.nome}
          <span className="text-xs font-normal text-muted-foreground">
            {ROTULO_DO_TIPO[v.tipo]}
            {v.privada && " · privada"}
          </span>
        </button>
      ))}
    </div>
  );
}

interface PropsDaNova {
  dono: DonoVisualizacao;
  config: ConfigVisualizacao | undefined;
  aoCriar: (id: string) => void;
}

// no painel, o filtro da nova (o de "Minhas tarefas") vira o filtro global; sem cards, ele nasce com o
// modelo simples
function configDaNova(config: ConfigVisualizacao | undefined, tipo: TipoVisualizacao) {
  if (config === undefined || tipo !== "painel") return config;
  const { filtros, ...resto } = config;
  return filtros === undefined ? resto : { ...resto, filtroGlobal: filtros };
}

// sem nome, a nova leva o nome do tipo; a config só vai quando a tela dá uma
function corpoDaNova(p: PropsDaNova, tipo: TipoVisualizacao, nome: string) {
  const config = configDaNova(p.config, tipo);
  return {
    tipo,
    nome: nome.trim() || ROTULO_DO_TIPO[tipo],
    dono: p.dono,
    ...(config && { config }),
  };
}

function NovaVisualizacao(p: PropsDaNova) {
  const criar = useCriarVisualizacao();
  const [tipo, setTipo] = useState<TipoVisualizacao>("lista");
  const [nome, setNome] = useState("");
  const enviar = () =>
    criar.mutate(corpoDaNova(p, tipo, nome), { onSuccess: (v) => p.aoCriar(v.id) });
  return (
    <form
      className="flex flex-col gap-2"
      onSubmit={(e) => {
        e.preventDefault();
        enviar();
      }}
    >
      <EscolhaDoTipo tipo={tipo} aoEscolher={setTipo} />
      <input
        aria-label="Nome da nova visualização"
        placeholder={ROTULO_DO_TIPO[tipo]}
        maxLength={60}
        value={nome}
        onChange={(e) => setNome(e.target.value)}
        className="h-8 rounded-md border border-input bg-card px-2 text-[13px]"
      />
      <Button type="submit" className="h-8" disabled={criar.isPending}>
        Criar visualização
      </Button>
      <ErroPerto texto={mensagemDoErro(criar.error)} />
    </form>
  );
}

function EscolhaDoTipo(p: { tipo: TipoVisualizacao; aoEscolher: (t: TipoVisualizacao) => void }) {
  return (
    <fieldset className="flex flex-wrap gap-3">
      <legend className="mb-1 text-texto-2">Tipo</legend>
      {(["lista", "quadro", "painel", "calendario", "gantt", "tabela"] as const).map((t) => (
        <label key={t} className="flex items-center gap-1.5">
          <input type="radio" name="tipo" checked={p.tipo === t} onChange={() => p.aoEscolher(t)} />
          {ROTULO_DO_TIPO[t]}
        </label>
      ))}
    </fieldset>
  );
}
