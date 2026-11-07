import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import {
  useEscritasDoFormulario,
  useFormularios,
  type EscritasDoFormulario,
  type Formulario,
} from "../../api/formularios";
import type { Lista } from "../../api/tipos";
import { CabecalhoDoCadastro, ListaDoCadastro } from "../cadastros/partes-do-cadastro";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { EditorDoFormulario } from "./editor-do-formulario";
import { TEMPLATES } from "./templates";

interface Props {
  lista: Lista;
  aoFechar: () => void;
}

// os formulários de uma lista (só o gestor chega aqui); abrir um troca a lista pelo editor
export function FormulariosDaLista({ lista, aoFechar }: Props) {
  const consulta = useFormularios(lista.id);
  const escritas = useEscritasDoFormulario(lista.id);
  const [abertoId, setAbertoId] = useState<string>();
  const aberto = consulta.data?.find((f) => f.id === abertoId);
  if (aberto !== undefined) {
    return (
      <EditorDoFormulario
        key={aberto.id}
        formulario={aberto}
        escritas={escritas}
        aoVoltar={() => setAbertoId(undefined)}
      />
    );
  }
  return (
    <section aria-label={`Formulários de ${lista.nome}`} className="flex max-w-2xl flex-col gap-4">
      <CabecalhoDoCadastro titulo={`Formulários de ${lista.nome}`} aoFechar={aoFechar} />
      <ListaDoCadastro
        consulta={consulta}
        carregando="Carregando os formulários"
        erro="Não foi possível carregar os formulários desta lista. Confira a conexão e tente de novo."
        vazio="Nenhum formulário nesta lista. Cada envio de um formulário vira uma tarefa aqui."
      >
        {(itens) =>
          itens.map((f) => <LinhaDoFormulario key={f.id} formulario={f} aoAbrir={setAbertoId} />)
        }
      </ListaDoCadastro>
      <NovoFormulario listaId={lista.id} escritas={escritas} aoCriar={setAbertoId} />
    </section>
  );
}

function LinhaDoFormulario(p: { formulario: Formulario; aoAbrir: (id: string) => void }) {
  const { formulario: f } = p;
  return (
    <li className="flex items-center gap-3 border-b px-3 py-2 last:border-b-0">
      <span className="flex-1 truncate text-sm">{f.nome}</span>
      <span className="text-[13px] text-muted-foreground">
        {f.publicado ? "Publicado" : "Despublicado"} · {f.perguntas.length} perguntas
      </span>
      <Button
        variante="contorno"
        className="h-8"
        aria-label={`Abrir ${f.nome}`}
        onClick={() => p.aoAbrir(f.id)}
      >
        Abrir
      </Button>
    </li>
  );
}

interface NovoProps {
  listaId: string;
  escritas: EscritasDoFormulario;
  aoCriar: (id: string) => void;
}

// começa por um template (dado do front) ou do zero; nasce despublicado
function NovoFormulario({ listaId, escritas, aoCriar }: NovoProps) {
  const [chave, setChave] = useState("");
  const [nome, setNome] = useState("");
  const { criar } = escritas;
  const template = TEMPLATES.find((t) => t.chave === chave);
  const escolher = (nova: string) => {
    setChave(nova);
    setNome(TEMPLATES.find((t) => t.chave === nova)?.formulario.nome ?? "");
  };
  const enviar = () => {
    const base = template?.formulario ?? { nome };
    criar.mutate({ ...base, nome: nome.trim(), listaId }, { onSuccess: (f) => aoCriar(f.id) });
  };
  return (
    <div className="flex flex-col gap-2 border-t pt-4">
      <h2 className="text-sm font-medium">Novo formulário</h2>
      <div className="flex flex-wrap items-end gap-2">
        <EscolhaDoTemplate chave={chave} aoEscolher={escolher} />
        <label className="flex min-w-48 flex-1 flex-col gap-1 text-[13px]">
          Nome do formulário
          <Input value={nome} maxLength={120} onChange={(e) => setNome(e.target.value)} />
        </label>
        <Button disabled={nome.trim() === "" || criar.isPending} onClick={enviar}>
          Criar formulário
        </Button>
      </div>
      <ErroPerto texto={mensagemDoErro(criar.error)} />
    </div>
  );
}

function EscolhaDoTemplate(p: { chave: string; aoEscolher: (chave: string) => void }) {
  return (
    <label className="flex flex-col gap-1 text-[13px]">
      Começar por
      <select
        className="h-10 rounded-lg border border-input bg-card px-2 text-sm"
        value={p.chave}
        onChange={(e) => p.aoEscolher(e.target.value)}
      >
        <option value="">Do zero</option>
        {TEMPLATES.map((t) => (
          <option key={t.chave} value={t.chave}>
            {t.rotulo}
          </option>
        ))}
      </select>
    </label>
  );
}
