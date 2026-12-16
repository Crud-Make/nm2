import { useState } from "react";

import { Input } from "@/ui/input";

import { useAbrirDireta, type ConversaChat } from "../api/chat";
import { iniciais, textoDoErro } from "../formatacao";
import type { Pessoa } from "../pessoas";

function ListaDePessoas(p: {
  pessoas: Pessoa[];
  ocupado: boolean;
  aoEscolher: (id: string) => void;
}) {
  if (p.pessoas.length === 0) {
    return (
      <p className="py-8 text-center text-sm text-muted-foreground">
        Ninguém encontrado
      </p>
    );
  }
  return (
    <div className="max-h-72 space-y-1 overflow-y-auto">
      {p.pessoas.map((pessoa) => (
        <button
          key={pessoa.id}
          type="button"
          className="flex w-full items-center gap-3 rounded-lg p-2 text-left hover:bg-muted disabled:opacity-50"
          disabled={p.ocupado}
          onClick={() => p.aoEscolher(pessoa.id)}
        >
          <span className="grid h-9 w-9 place-items-center rounded-lg bg-muted text-sm">
            {iniciais(pessoa.nome)}
          </span>
          <span className="text-sm font-medium">{pessoa.nome}</span>
        </button>
      ))}
    </div>
  );
}

export function AbaDireta(p: {
  pessoas: Pessoa[];
  aoCriar: (c: ConversaChat) => void;
}) {
  const abrir = useAbrirDireta();
  const [busca, setBusca] = useState("");
  const [erro, setErro] = useState<string>();
  const termo = busca.trim().toLowerCase();
  const visiveis = p.pessoas.filter((pessoa) =>
    pessoa.nome.toLowerCase().includes(termo),
  );
  const escolher = (id: string) =>
    abrir.mutate(id, {
      onSuccess: (conversa) => p.aoCriar(conversa),
      onError: (falha) =>
        setErro(
          textoDoErro(
            falha,
            "Não foi possível abrir a conversa. Tente de novo.",
          ),
        ),
    });
  return (
    <div className="space-y-3">
      <Input
        aria-label="Buscar colaborador"
        placeholder="Buscar colaborador..."
        value={busca}
        autoFocus
        onChange={(e) => setBusca(e.target.value)}
      />
      {erro !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {erro}
        </p>
      )}
      <ListaDePessoas
        pessoas={visiveis}
        ocupado={abrir.isPending}
        aoEscolher={escolher}
      />
    </div>
  );
}
