import { useState } from "react";

import { Button } from "@/ui/button";

import type { Acao } from "../api/automacoes";
import { MAXIMO, novaAcao } from "../regra";
import { ACOES, ACOES_DE_CONVERSA, opcoesDe } from "../rotulos";
import { Escolha, ErroDoCampo } from "./campo";
import { CamposDaAcao } from "./campos-da-acao";

interface Props {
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

export function EditorDeAcoes({ acoes, erros, semAcao, aoMudar }: Props) {
  const ordem = useAcoesEmOrdem({ acoes, aoMudar });
  return (
    <fieldset className="space-y-3">
      <legend className="text-sm font-medium">Fazer, nesta ordem</legend>
      <ol className="divide-y border-y">
        {acoes.map((a, i) => (
          <Linha
            key={ordem.chaves[i]}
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
      {acoes.length < MAXIMO && <NovaAcao aoIncluir={ordem.incluir} />}
    </fieldset>
  );
}

function NovaAcao({ aoIncluir }: { aoIncluir: (tipo: Acao["tipo"]) => void }) {
  const [tipo, setTipo] = useState<Acao["tipo"]>("mandar_mensagem");
  return (
    <div className="flex flex-wrap gap-2">
      <div className="w-52">
        <Escolha
          id="regra-nova-acao"
          rotulo="Tipo da nova ação"
          valor={tipo}
          opcoes={opcoesDe(ACOES_DE_CONVERSA)}
          aoMudar={setTipo}
        />
      </div>
      <Button variante="contorno" onClick={() => aoIncluir(tipo)}>
        Incluir ação
      </Button>
    </div>
  );
}

interface PropsDaLinha {
  indice: number;
  total: number;
  acao: Acao;
  erro?: string;
  aoMudar: (a: Acao) => void;
  aoMover: (para: number) => void;
  aoTirar: () => void;
}

function Linha({ indice: i, acao, erro, aoMudar, ...resto }: PropsDaLinha) {
  const n = i + 1;
  return (
    <li className="space-y-2 py-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="text-sm font-medium">
          <span className="text-muted-foreground tabular-nums">{n}.</span> {ACOES[acao.tipo]}
        </p>
        <Ordem indice={i} {...resto} />
      </div>
      <CamposDaAcao n={n} acao={acao} invalido={erro !== undefined} aoMudar={aoMudar} />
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
