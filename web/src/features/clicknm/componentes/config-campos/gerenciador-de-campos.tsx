import { cn } from "cn";
import { useState } from "react";

import { Button } from "@/ui/button";

import { useCamposDoEscritorio, useEscritasDeCampo, type Campo } from "../../api/campos";
import type { Espaco } from "../../api/tipos";
import { CabecalhoDoCadastro, ListaDoCadastro } from "../cadastros/partes-do-cadastro";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import {
  ROTULO_DO_TIPO_CAMPO,
  niveisDaArvore,
  plural,
  rotuloDoDono,
  type NoDaArvore,
} from "./config";
import { EditorDoCampo } from "./editor-do-campo";

// "novo" abre o editor vazio; um Campo abre a edição dele
type Edicao = "novo" | Campo | undefined;

// o gerenciador central: todos os campos do escritório, onde vale cada um, e a lixeira
export function GerenciadorDeCampos(p: { espacos: readonly Espaco[]; aoFechar: () => void }) {
  const [lixeira, setLixeira] = useState(false);
  const [edicao, setEdicao] = useState<Edicao>();
  const campos = useCamposDoEscritorio(lixeira);
  const { restaurar } = useEscritasDeCampo();
  const nos = niveisDaArvore(p.espacos);
  const trocarFiltro = (valor: boolean) => {
    setLixeira(valor);
    setEdicao(undefined);
  };
  return (
    <section aria-label="Campos" className="flex max-w-2xl flex-col gap-4">
      <CabecalhoDoCadastro titulo="Campos" aoFechar={p.aoFechar} />
      <div role="group" aria-label="Filtro" className="flex gap-1 text-[13px]">
        <Filtro rotulo="Em uso" ativo={!lixeira} aoClicar={() => trocarFiltro(false)} />
        <Filtro rotulo="Lixeira" ativo={lixeira} aoClicar={() => trocarFiltro(true)} />
      </div>
      {!lixeira && <AreaDeEdicao edicao={edicao} espacos={p.espacos} aoEditar={setEdicao} />}
      <ListaDoCadastro
        consulta={campos}
        carregando="Carregando os campos"
        erro="Não foi possível carregar os campos. Confira a conexão e tente de novo."
        vazio={lixeira ? "A lixeira está vazia." : "O escritório ainda não criou nenhum campo."}
      >
        {(itens) =>
          itens.map((c) => (
            <LinhaDoCampo
              key={c.id}
              campo={c}
              nos={nos}
              acao={lixeira ? "Restaurar" : "Editar"}
              aoAgir={() => (lixeira ? restaurar.mutate(c.id) : setEdicao(c))}
            />
          ))
        }
      </ListaDoCadastro>
      <ErroPerto texto={mensagemDoErro(restaurar.error)} />
    </section>
  );
}

function AreaDeEdicao(p: {
  edicao: Edicao;
  espacos: readonly Espaco[];
  aoEditar: (e: Edicao) => void;
}) {
  if (p.edicao === undefined) {
    return (
      <Button className="h-8 self-start" onClick={() => p.aoEditar("novo")}>
        Criar campo
      </Button>
    );
  }
  const campo = p.edicao === "novo" ? undefined : p.edicao;
  return (
    <EditorDoCampo
      key={campo?.id ?? "novo"}
      campo={campo}
      espacos={p.espacos}
      aoFechar={() => p.aoEditar(undefined)}
    />
  );
}

function Filtro(p: { rotulo: string; ativo: boolean; aoClicar: () => void }) {
  return (
    <button
      type="button"
      aria-pressed={p.ativo}
      onClick={p.aoClicar}
      className={cn(
        "h-7 rounded-md px-2 text-texto-2 hover:bg-pairar",
        p.ativo && "bg-muted font-medium text-foreground",
      )}
    >
      {p.rotulo}
    </button>
  );
}

function LinhaDoCampo(p: {
  campo: Campo;
  nos: readonly NoDaArvore[];
  acao: "Editar" | "Restaurar";
  aoAgir: () => void;
}) {
  const { campo } = p;
  const usos = campo.usos;
  return (
    <li className="flex items-center gap-3 border-b px-3 py-2 text-[13px] last:border-b-0">
      <div className="min-w-0 flex-1">
        <p className="truncate font-medium">
          {campo.nome}
          {campo.obrigatorio && (
            <span className="ml-2 text-xs font-normal text-texto-2">obrigatório</span>
          )}
        </p>
        <p className="text-xs text-muted-foreground">
          {ROTULO_DO_TIPO_CAMPO[campo.tipo]} · {rotuloDoDono(campo.dono, p.nos)}
        </p>
      </div>
      {usos !== undefined && (
        <p className="text-right text-xs text-texto-2 tabular-nums">
          acrescentado em {plural(usos.listas, "lista", "listas")} ·{" "}
          {plural(usos.valores, "tarefa", "tarefas")} com valor
        </p>
      )}
      <button
        type="button"
        aria-label={`${p.acao} ${campo.nome}`}
        onClick={p.aoAgir}
        className="text-xs text-muted-foreground hover:text-foreground"
      >
        {p.acao}
      </button>
    </li>
  );
}
