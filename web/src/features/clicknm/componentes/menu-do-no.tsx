import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";

import { useEscritasDoNo, type Alvo } from "../api/estrutura";
import type { No } from "../api/tipos";
import { arquivadoDe, idDoNo, nomeDoNo, type Acao } from "./acoes";
import { ApagarNo } from "./apagar-no";
import { ErroPerto, mensagemDoErro } from "./erro-perto";
import { Flutuante } from "./visualizacoes/flutuante";

interface Props {
  no: No;
  aoAgir: (acao: Acao) => void;
}

type Passo = "menu" | "duplicar" | "template" | "apagar";

const BOTAO_DO_MENU = "h-8 justify-start px-2";

const NOME_DO_TIPO = { espaco: "espaço", pasta: "pasta", lista: "lista" } as const;

// o menu do nó na árvore (055-A2): funções, arquivar, duplicar, salvar como template, apagar
export function MenuDoNo({ no, aoAgir }: Props) {
  const nome = nomeDoNo(no);
  return (
    <Flutuante
      rotulo={
        <>
          <span aria-hidden>Mais</span>
          <span className="sr-only">{`Mais ações de ${nome}`}</span>
        </>
      }
      titulo={`Ações de ${nome}`}
      largura="w-60 left-auto right-0"
    >
      {(fechar) => <Opcoes no={no} aoAgir={aoAgir} aoFechar={fechar} />}
    </Flutuante>
  );
}

function Opcoes({ no, aoAgir, aoFechar }: Props & { aoFechar: () => void }) {
  const [passo, setPasso] = useState<Passo>("menu");
  const alvo: Alvo = { tipo: no.tipo, id: idDoNo(no) };
  const voltar = () => setPasso("menu");
  if (passo === "duplicar") return <Duplicar alvo={alvo} aoFeito={aoFechar} aoVoltar={voltar} />;
  if (passo === "template")
    return <SalvarTemplate alvo={alvo} aoFeito={aoFechar} aoVoltar={voltar} />;
  if (passo === "apagar") {
    return <ApagarNo alvo={alvo} nome={nomeDoNo(no)} aoFeito={aoFechar} aoVoltar={voltar} />;
  }
  const item = (rotulo: string, aoClicar: () => void) => (
    <Button variante="fantasma" className={BOTAO_DO_MENU} onClick={aoClicar}>
      {rotulo}
    </Button>
  );
  return (
    <div className="flex flex-col gap-1">
      {item("Funções", () => {
        aoFechar();
        aoAgir({ tipo: "funcoes", no });
      })}
      <Arquivar alvo={alvo} arquivado={arquivadoDe(no)} aoFeito={aoFechar} />
      {item("Duplicar", () => setPasso("duplicar"))}
      {item("Salvar como template", () => setPasso("template"))}
      <Button
        variante="fantasma"
        className={`${BOTAO_DO_MENU} text-destructive`}
        onClick={() => setPasso("apagar")}
      >
        Apagar
      </Button>
    </div>
  );
}

function Arquivar(p: { alvo: Alvo; arquivado: boolean; aoFeito: () => void }) {
  const { arquivar } = useEscritasDoNo();
  return (
    <>
      <Button
        variante="fantasma"
        className={BOTAO_DO_MENU}
        disabled={arquivar.isPending}
        onClick={() =>
          arquivar.mutate({ alvo: p.alvo, arquivar: !p.arquivado }, { onSuccess: p.aoFeito })
        }
      >
        {p.arquivado ? "Desarquivar" : "Arquivar"}
      </Button>
      <ErroPerto texto={mensagemDoErro(arquivar.error)} />
    </>
  );
}

interface PassoProps {
  alvo: Alvo;
  aoFeito: () => void;
  aoVoltar: () => void;
}

function Duplicar({ alvo, aoFeito, aoVoltar }: PassoProps) {
  const { duplicar } = useEscritasDoNo();
  const [comTarefas, setComTarefas] = useState(false);
  return (
    <div className="flex flex-col gap-2">
      <p>Copia com tudo o que há dentro: pastas, listas, status, campos e funções.</p>
      <label className="flex items-center gap-2">
        <input
          type="checkbox"
          checked={comTarefas}
          onChange={(e) => setComTarefas(e.target.checked)}
        />
        Copiar as tarefas
      </label>
      <ErroPerto texto={mensagemDoErro(duplicar.error)} />
      <div className="flex gap-2">
        <Button
          className="h-8"
          disabled={duplicar.isPending}
          onClick={() => duplicar.mutate({ alvo, comTarefas }, { onSuccess: aoFeito })}
        >
          Duplicar {NOME_DO_TIPO[alvo.tipo]}
        </Button>
        <Button variante="contorno" className="h-8" onClick={aoVoltar}>
          Voltar
        </Button>
      </div>
    </div>
  );
}

function SalvarTemplate({ alvo, aoFeito, aoVoltar }: PassoProps) {
  const { salvarComoTemplate } = useEscritasDoNo();
  const [nome, setNome] = useState("");
  const [erro, setErro] = useState<string>();
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    const limpo = nome.trim();
    if (limpo === "" || limpo.length > 60) return setErro("O nome precisa ter de 1 a 60 letras");
    setErro(undefined);
    salvarComoTemplate.mutate(
      { alvo, nome: limpo },
      { onSuccess: aoFeito, onError: (x) => setErro(mensagemDoErro(x)) },
    );
  };
  return (
    <form noValidate onSubmit={enviar} className="flex flex-col gap-2">
      <p>Guarda a estrutura, sem as tarefas, para criar outro igual depois.</p>
      <input
        aria-label="Nome do template"
        maxLength={60}
        value={nome}
        aria-invalid={erro !== undefined}
        onChange={(e) => setNome(e.target.value)}
        className="h-8 rounded-md border border-input bg-card px-2 text-[13px]"
      />
      <ErroPerto texto={erro} />
      <div className="flex gap-2">
        <Button type="submit" className="h-8" disabled={salvarComoTemplate.isPending}>
          Salvar template
        </Button>
        <Button variante="contorno" className="h-8" onClick={aoVoltar}>
          Voltar
        </Button>
      </div>
    </form>
  );
}
