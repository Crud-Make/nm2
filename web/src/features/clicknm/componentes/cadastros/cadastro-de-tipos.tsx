import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";

import { useCadastroDeTipos, useTiposDeTarefa } from "../../api/cadastros";
import type { TipoTarefa } from "../../api/tipos";
import { ROTULO_DO_TIPO, TIPOS_DO_SISTEMA } from "../../rotulos";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { CabecalhoDoCadastro, ListaDoCadastro } from "./partes-do-cadastro";

const CAMPO = "h-8 rounded-md border border-input bg-card px-2 text-[13px]";
const LIMITE = 20;

type Escritas = ReturnType<typeof useCadastroDeTipos>;

// até 20 tipos do escritório; os do sistema não se apagam
export function CadastroDeTipos({ aoFechar }: { aoFechar: () => void }) {
  const tipos = useTiposDeTarefa();
  const escritas = useCadastroDeTipos();
  const erro = escritas.criar.error ?? escritas.editar.error ?? escritas.apagar.error;
  const total = tipos.data?.length ?? 0;
  return (
    <section aria-label="Tipos de tarefa" className="flex max-w-lg flex-col gap-4">
      <CabecalhoDoCadastro titulo="Tipos de tarefa" aoFechar={aoFechar} />
      <p className="text-[13px] text-muted-foreground">
        Do sistema: {TIPOS_DO_SISTEMA.map((t) => ROTULO_DO_TIPO[t]).join(", ")}.
      </p>
      <ListaDoCadastro
        consulta={tipos}
        carregando="Carregando os tipos"
        erro="Não foi possível carregar os tipos de tarefa."
        vazio="O escritório ainda não criou nenhum tipo."
      >
        {(itens) =>
          itens.map((t) => (
            <LinhaDoTipo key={`${t.id}:${t.nome}:${t.icone ?? ""}`} tipo={t} escritas={escritas} />
          ))
        }
      </ListaDoCadastro>
      <ErroPerto texto={mensagemDoErro(erro)} />
      {total < LIMITE ? (
        <NovoTipo escritas={escritas} />
      ) : (
        <p className="text-[13px] text-muted-foreground">Limite de {LIMITE} tipos atingido.</p>
      )}
    </section>
  );
}

function LinhaDoTipo({ tipo, escritas }: { tipo: TipoTarefa; escritas: Escritas }) {
  const [nome, setNome] = useState(tipo.nome);
  const [icone, setIcone] = useState(tipo.icone ?? "");
  const gravar = () => {
    const limpo = nome.trim();
    if (limpo === "") return setNome(tipo.nome);
    if (limpo === tipo.nome && icone === (tipo.icone ?? "")) return;
    escritas.editar.mutate({ id: tipo.id, nome: limpo, icone: icone.trim() });
  };
  return (
    <li className="flex h-10 items-center gap-2 border-b px-3 last:border-b-0">
      <input
        aria-label={`Nome de ${tipo.nome}`}
        value={nome}
        maxLength={40}
        onChange={(e) => setNome(e.target.value)}
        onBlur={gravar}
        className={`${CAMPO} min-w-0 flex-1`}
      />
      <input
        aria-label={`Ícone de ${tipo.nome}`}
        value={icone}
        maxLength={40}
        placeholder="Ícone"
        onChange={(e) => setIcone(e.target.value)}
        onBlur={gravar}
        className={`${CAMPO} w-28`}
      />
      <button
        type="button"
        aria-label={`Apagar ${tipo.nome}`}
        className="text-xs text-muted-foreground hover:text-foreground"
        onClick={() => escritas.apagar.mutate(tipo.id)}
      >
        Apagar
      </button>
    </li>
  );
}

function NovoTipo({ escritas }: { escritas: Escritas }) {
  const [nome, setNome] = useState("");
  const [icone, setIcone] = useState("");
  const enviar = (evento: FormEvent<HTMLFormElement>) => {
    evento.preventDefault();
    const limpo = nome.trim();
    if (limpo === "") return;
    const corpo = icone.trim() === "" ? { nome: limpo } : { nome: limpo, icone: icone.trim() };
    escritas.criar.mutate(corpo, {
      onSuccess: () => {
        setNome("");
        setIcone("");
      },
    });
  };
  return (
    <form onSubmit={enviar} className="flex items-center gap-2">
      <input
        aria-label="Nome do tipo novo"
        value={nome}
        maxLength={40}
        onChange={(e) => setNome(e.target.value)}
        className={`${CAMPO} min-w-0 flex-1`}
      />
      <input
        aria-label="Ícone do tipo novo"
        value={icone}
        maxLength={40}
        placeholder="Ícone"
        onChange={(e) => setIcone(e.target.value)}
        className={`${CAMPO} w-28`}
      />
      <Button type="submit" className="h-8" disabled={escritas.criar.isPending}>
        Criar tipo
      </Button>
    </form>
  );
}
