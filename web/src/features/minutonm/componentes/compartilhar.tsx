import { useState } from "react";

import { Button } from "@/ui/button";

import {
  useCompartilhamentos,
  useCompartilhar,
  useEquipe,
  type Compartilhamento,
} from "../api/biblioteca";
import { mensagemDaBiblioteca } from "../formatacao-da-biblioteca";

type Permissao = Compartilhamento["permissao"] | "";

interface Props {
  alvo: "pasta" | "item";
  id: string;
  nome: string;
  aoTerminar: () => void;
}

const OPCOES: [Permissao, string][] = [
  ["", "Não vê"],
  ["ver", "Ver"],
  ["editar", "Ver e editar"],
];

function listaDe(
  equipe: Permissao,
  pessoas: Record<string, Permissao>,
): Compartilhamento[] {
  const daEquipe: Compartilhamento[] =
    equipe === "" ? [] : [{ com: "equipe", permissao: equipe }];
  const porPessoa = Object.entries(pessoas).flatMap(([usuarioId, permissao]) =>
    permissao === "" ? [] : [{ com: "usuario" as const, usuarioId, permissao }],
  );
  return [...daEquipe, ...porPessoa];
}

// com a equipe inteira ou com pessoas do escritório, ver ou ver e editar; vale para o que está dentro da pasta
export function Compartilhar(p: Props) {
  const atual = useCompartilhamentos(p.alvo, p.id);
  if (atual.isPending) {
    return (
      <p className="text-sm text-muted-foreground">
        Lendo o compartilhamento de hoje…
      </p>
    );
  }
  if (atual.isError) {
    return (
      <div className="space-y-2">
        <p role="alert" className="text-sm text-destructive">
          {mensagemDaBiblioteca(atual.error, "ler o compartilhamento")}
        </p>
        <Button variante="fantasma" onClick={p.aoTerminar}>
          Fechar
        </Button>
      </div>
    );
  }
  return <Formulario {...p} atual={atual.data} />;
}

function Formulario({
  alvo,
  id,
  nome,
  aoTerminar,
  atual,
}: Props & { atual: Compartilhamento[] }) {
  const compartilhar = useCompartilhar();
  const [equipe, setEquipe] = useState<Permissao>(
    atual.find((c) => c.com === "equipe")?.permissao ?? "",
  );
  const [pessoas, setPessoas] = useState<Record<string, Permissao>>(() =>
    Object.fromEntries(
      atual.flatMap((c): [string, Permissao][] =>
        c.com === "usuario" && c.usuarioId ? [[c.usuarioId, c.permissao]] : [],
      ),
    ),
  );
  const gravar = () =>
    compartilhar.mutate(
      { alvo, id, lista: listaDe(equipe, pessoas) },
      { onSuccess: aoTerminar },
    );
  return (
    <fieldset className="space-y-3 rounded-lg border border-border p-3">
      <legend className="px-1 text-sm font-medium">Compartilhar {nome}</legend>
      <p className="text-sm text-muted-foreground">
        Sem ninguém marcado, só você vê.
      </p>
      <Permissoes rotulo="Equipe inteira" valor={equipe} aoMudar={setEquipe} />
      <Pessoas pessoas={pessoas} aoMudar={setPessoas} />
      {compartilhar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDaBiblioteca(compartilhar.error, "compartilhar")}
        </p>
      )}
      <div className="flex gap-2">
        <Button disabled={compartilhar.isPending} onClick={gravar}>
          {compartilhar.isPending ? "Gravando…" : "Gravar compartilhamento"}
        </Button>
        <Button variante="fantasma" onClick={aoTerminar}>
          Cancelar
        </Button>
      </div>
    </fieldset>
  );
}

function Pessoas(p: {
  pessoas: Record<string, Permissao>;
  aoMudar: (pessoas: Record<string, Permissao>) => void;
}) {
  const equipe = useEquipe();
  if (equipe.isPending)
    return <p className="text-sm text-muted-foreground">Lendo a equipe…</p>;
  if (equipe.isError) {
    return (
      <p role="alert" className="text-sm text-destructive">
        Não foi possível ler a equipe. A equipe inteira ainda pode ser
        escolhida.
      </p>
    );
  }
  return (
    <div className="space-y-1">
      {equipe.data.map((u) => (
        <Permissoes
          key={u.id}
          rotulo={u.nome}
          valor={p.pessoas[u.id] ?? ""}
          aoMudar={(permissao) =>
            p.aoMudar({ ...p.pessoas, [u.id]: permissao })
          }
        />
      ))}
    </div>
  );
}

function Permissoes(p: {
  rotulo: string;
  valor: Permissao;
  aoMudar: (v: Permissao) => void;
}) {
  return (
    <label className="flex items-center justify-between gap-3 text-sm">
      <span className="truncate">{p.rotulo}</span>
      <select
        aria-label={`Permissão de ${p.rotulo}`}
        className="h-8 rounded-md border border-input bg-card px-2 text-sm"
        value={p.valor}
        onChange={(e) =>
          p.aoMudar(OPCOES.find(([v]) => v === e.target.value)?.[0] ?? "")
        }
      >
        {OPCOES.map(([valor, rotulo]) => (
          <option key={valor} value={valor}>
            {rotulo}
          </option>
        ))}
      </select>
    </label>
  );
}
