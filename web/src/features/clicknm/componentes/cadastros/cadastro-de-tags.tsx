import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";

import { useCadastroDeTags, useTagsDoEspaco } from "../../api/cadastros";
import type { Espaco, Tag } from "../../api/tipos";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { CabecalhoDoCadastro, ListaDoCadastro } from "./partes-do-cadastro";

const COR_PADRAO = "#6b7280";
const CAMPO = "h-8 rounded-md border border-input bg-card px-2 text-[13px]";

type Escritas = ReturnType<typeof useCadastroDeTags>;

// tags valem só no espaço; nome repetido (sem diferenciar maiúscula) o servidor recusa
export function CadastroDeTags({ espaco, aoFechar }: { espaco: Espaco; aoFechar: () => void }) {
  const tags = useTagsDoEspaco(espaco.id);
  const escritas = useCadastroDeTags();
  const erro = escritas.criar.error ?? escritas.editar.error ?? escritas.apagar.error;
  return (
    <section aria-label={`Tags de ${espaco.nome}`} className="flex max-w-lg flex-col gap-4">
      <CabecalhoDoCadastro titulo={`Tags de ${espaco.nome}`} aoFechar={aoFechar} />
      <ListaDoCadastro
        consulta={tags}
        carregando="Carregando as tags"
        erro="Não foi possível carregar as tags."
        vazio="Nenhuma tag neste espaço."
      >
        {(itens) =>
          itens.map((t) => (
            <LinhaDaTag key={`${t.id}:${t.nome}:${t.cor}`} tag={t} escritas={escritas} />
          ))
        }
      </ListaDoCadastro>
      <ErroPerto texto={mensagemDoErro(erro)} />
      <NovaTag espacoId={espaco.id} escritas={escritas} />
    </section>
  );
}

function LinhaDaTag({ tag, escritas }: { tag: Tag; escritas: Escritas }) {
  const [nome, setNome] = useState(tag.nome);
  const gravarNome = () => {
    const limpo = nome.trim();
    if (limpo === "" || limpo === tag.nome) return setNome(tag.nome);
    escritas.editar.mutate({ id: tag.id, nome: limpo });
  };
  return (
    <li className="flex h-10 items-center gap-2 border-b px-3 last:border-b-0">
      <input
        type="color"
        aria-label={`Cor de ${tag.nome}`}
        defaultValue={tag.cor}
        onBlur={(e) =>
          e.target.value !== tag.cor &&
          escritas.editar.mutate({ id: tag.id, cor: e.target.value.toLowerCase() })
        }
        className="h-7 w-9 rounded border"
      />
      <input
        aria-label={`Nome de ${tag.nome}`}
        value={nome}
        maxLength={40}
        onChange={(e) => setNome(e.target.value)}
        onBlur={gravarNome}
        className={`${CAMPO} min-w-0 flex-1`}
      />
      <button
        type="button"
        aria-label={`Apagar ${tag.nome}`}
        className="text-xs text-muted-foreground hover:text-foreground"
        onClick={() => escritas.apagar.mutate(tag.id)}
      >
        Apagar
      </button>
    </li>
  );
}

function NovaTag({ espacoId, escritas }: { espacoId: string; escritas: Escritas }) {
  const [nome, setNome] = useState("");
  const [cor, setCor] = useState(COR_PADRAO);
  const enviar = (evento: FormEvent<HTMLFormElement>) => {
    evento.preventDefault();
    const limpo = nome.trim();
    if (limpo === "") return;
    escritas.criar.mutate({ espacoId, nome: limpo, cor }, { onSuccess: () => setNome("") });
  };
  return (
    <form onSubmit={enviar} className="flex items-center gap-2">
      <input
        type="color"
        aria-label="Cor da tag nova"
        value={cor}
        onChange={(e) => setCor(e.target.value.toLowerCase())}
        className="h-8 w-10 rounded border"
      />
      <input
        aria-label="Nome da tag nova"
        value={nome}
        maxLength={40}
        onChange={(e) => setNome(e.target.value)}
        className={`${CAMPO} min-w-0 flex-1`}
      />
      <Button type="submit" className="h-8" disabled={escritas.criar.isPending}>
        Criar tag
      </Button>
    </form>
  );
}
