import { useState } from "react";

import { Button } from "@/ui/button";

import type { Acao } from "../api/automacoes";
import { acaoDo, acoesDo, type Catalogo } from "../api/catalogo";
import { LIMITES, novaAcao, type Alvo, type Escopo } from "../regra";
import { Escolha, ErroDoCampo } from "./campo";
import { CamposDaAcao } from "./campos-da-acao";
import { CamposDaAcaoDeTarefa } from "./campos-da-acao-de-tarefa";

interface Contexto {
  catalogo: Catalogo;
  alvo: Alvo;
  escopo: Escopo;
}

interface Props extends Contexto {
  acoes: Acao[];
  erros: Record<number, string>;
  semAcao?: string;
  aoMudar: (a: Acao[]) => void;
}

function trocarDeLugar<T>(lista: T[], de: number, para: number): T[] {
  const nova = [...lista];
  const [tirado] = nova.splice(de, 1);
  if (tirado !== undefined) nova.splice(para, 0, tirado);
  return nova;
}

// chave estável por ação: subir e descer não trocam o campo em edição de linha
function useAcoesEmOrdem({ acoes, aoMudar }: Pick<Props, "acoes" | "aoMudar">) {
  const [chaves, setChaves] = useState(() => acoes.map((_, i) => i));
  return {
    chaves,
    trocar: (i: number, a: Acao) => aoMudar(acoes.map((x, j) => (j === i ? a : x))),
    mover: (i: number, para: number) => {
      setChaves(trocarDeLugar(chaves, i, para));
      aoMudar(trocarDeLugar(acoes, i, para));
    },
    incluir: (tipo: Acao["tipo"]) => {
      setChaves([...chaves, Math.max(-1, ...chaves) + 1]);
      aoMudar([...acoes, novaAcao(tipo)]);
    },
    tirar: (i: number) => {
      setChaves(chaves.filter((_, j) => j !== i));
      aoMudar(acoes.filter((_, j) => j !== i));
    },
  };
}

export function EditorDeAcoes({ acoes, erros, semAcao, aoMudar, ...contexto }: Props) {
  const ordem = useAcoesEmOrdem({ acoes, aoMudar });
  return (
    <fieldset className="space-y-3">
      <legend className="text-sm font-medium">Fazer, nesta ordem</legend>
      <ol className="divide-y border-y">
        {acoes.map((a, i) => (
          <Linha
            key={ordem.chaves[i]}
            {...contexto}
            indice={i}
            total={acoes.length}
            acao={a}
            erro={erros[i]}
            aoMudar={(nova) => ordem.trocar(i, nova)}
            aoMover={(para) => ordem.mover(i, para)}
            aoTirar={() => ordem.tirar(i)}
          />
        ))}
      </ol>
      <ErroDoCampo id="regra-acoes-erro">{semAcao}</ErroDoCampo>
      {acoes.length < LIMITES[contexto.alvo].acoes && (
        <NovaAcao {...contexto} aoIncluir={ordem.incluir} />
      )}
    </fieldset>
  );
}

function NovaAcao(p: Contexto & { aoIncluir: (tipo: Acao["tipo"]) => void }) {
  const opcoes = acoesDo(p.catalogo, p.alvo).map((a) => [a.tipo, a.rotulo] as const);
  const [escolhido, setTipo] = useState<Acao["tipo"]>();
  const tipo = escolhido ?? opcoes[0]?.[0];
  if (tipo === undefined) return null;
  return (
    <div className="flex flex-wrap gap-2">
      <div className="w-52">
        <Escolha
          id="regra-nova-acao"
          rotulo="Tipo da nova ação"
          valor={tipo}
          opcoes={opcoes}
          aoMudar={setTipo}
        />
      </div>
      <Button variante="contorno" onClick={() => p.aoIncluir(tipo)}>
        Incluir ação
      </Button>
    </div>
  );
}

interface PropsDaLinha extends Contexto {
  indice: number;
  total: number;
  acao: Acao;
  erro?: string;
  aoMudar: (a: Acao) => void;
  aoMover: (para: number) => void;
  aoTirar: () => void;
}

function Linha({ indice: i, acao, erro, aoMudar, catalogo, escopo, ...resto }: PropsDaLinha) {
  const n = i + 1;
  const doCatalogo = acaoDo(catalogo, acao.tipo);
  const invalido = erro !== undefined;
  return (
    <li className="space-y-2 py-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="text-sm font-medium">
          <span className="text-muted-foreground tabular-nums">{n}.</span>{" "}
          {doCatalogo?.rotulo ?? acao.tipo}
        </p>
        <Ordem indice={i} {...resto} />
      </div>
      {doCatalogo?.alvo === "tarefa" ? (
        <CamposDaAcaoDeTarefa
          {...{ n, acao, escopo, invalido, aoMudar }}
          campos={doCatalogo.campos}
        />
      ) : (
        <CamposDaAcao {...{ n, acao, invalido, aoMudar }} />
      )}
      <ErroDoCampo id={`regra-acao-${n}-erro`}>{erro}</ErroDoCampo>
    </li>
  );
}

type PropsDaOrdem = Pick<PropsDaLinha, "indice" | "total" | "aoMover" | "aoTirar">;

function Ordem({ indice: i, total, aoMover, aoTirar }: PropsDaOrdem) {
  const n = i + 1;
  const botoes = [
    {
      rotulo: "Subir",
      nome: `Subir ação ${n}`,
      desligado: i === 0,
      aoClicar: () => aoMover(i - 1),
    },
    {
      rotulo: "Descer",
      nome: `Descer ação ${n}`,
      desligado: i === total - 1,
      aoClicar: () => aoMover(i + 1),
    },
    { rotulo: "Tirar", nome: `Tirar ação ${n}`, desligado: false, aoClicar: aoTirar },
  ];
  return (
    <div className="flex gap-1">
      {botoes.map((b) => (
        <Button
          key={b.rotulo}
          variante="fantasma"
          className="h-8 px-2"
          aria-label={b.nome}
          disabled={b.desligado}
          onClick={b.aoClicar}
        >
          {b.rotulo}
        </Button>
      ))}
    </div>
  );
}
