import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useBuscarContatos, type ContatoAchado } from "../api/lotes";

type Consulta = ReturnType<typeof useBuscarContatos>;

export const MAXIMO_DO_LOTE = 50;

interface Props {
  escolhidos: ContatoAchado[];
  aoMudar: (contatos: ContatoAchado[]) => void;
  // só o lote com molde marca o primeiro cliente
  comMolde?: boolean;
}

// busca pelo nome e junta os clientes do lote; no lote com molde, o primeiro escolhido é o molde
export function EscolhaDeClientes({
  escolhidos,
  aoMudar,
  comMolde = true,
}: Props) {
  const [busca, setBusca] = useState("");
  const achados = useBuscarContatos(busca);
  const cheio = escolhidos.length >= MAXIMO_DO_LOTE;
  const livres = (achados.data ?? []).filter(
    (c) => !escolhidos.some((e) => e.id === c.id),
  );
  return (
    <div className="space-y-2">
      <Label htmlFor="busca-do-lote">
        Clientes ({escolhidos.length} de até {MAXIMO_DO_LOTE})
      </Label>
      <Input
        id="busca-do-lote"
        placeholder="Buscar cliente pelo nome"
        value={busca}
        disabled={cheio}
        onChange={(e) => setBusca(e.target.value)}
      />
      <Achados
        achados={achados}
        livres={cheio ? [] : livres}
        aoIncluir={(c) => aoMudar([...escolhidos, c])}
      />
      <Escolhidos
        escolhidos={escolhidos}
        aoMudar={aoMudar}
        comMolde={comMolde}
      />
    </div>
  );
}

function Escolhidos({ escolhidos, aoMudar, comMolde }: Props) {
  if (escolhidos.length === 0) return null;
  return (
    <ol className="space-y-1 text-sm">
      {escolhidos.map((c, i) => (
        <li key={c.id} className="flex items-center gap-2">
          <span className="min-w-0 flex-1 truncate">
            {c.nome}
            {comMolde === true && i === 0 && (
              <span className="text-muted-foreground"> · molde</span>
            )}
          </span>
          <Button
            variante="fantasma"
            className="h-8"
            aria-label={`Tirar ${c.nome} do lote`}
            onClick={() => aoMudar(escolhidos.filter((e) => e.id !== c.id))}
          >
            Tirar
          </Button>
        </li>
      ))}
    </ol>
  );
}

interface PropsDosAchados {
  achados: Consulta;
  livres: ContatoAchado[];
  aoIncluir: (contato: ContatoAchado) => void;
}

function Achados({ achados, livres, aoIncluir }: PropsDosAchados) {
  return (
    <>
      {achados.isFetching && (
        <p className="text-sm text-muted-foreground">Buscando…</p>
      )}
      {achados.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível buscar os clientes.
        </p>
      )}
      {achados.isSuccess && livres.length === 0 && (
        <p className="text-sm text-muted-foreground">
          Nenhum cliente com esse nome.
        </p>
      )}
      {livres.length > 0 && (
        <ul className="divide-y border-y">
          {livres.map((c) => (
            <li
              key={c.id}
              className="flex items-center justify-between py-1 text-sm"
            >
              {c.nome}
              <Button
                variante="fantasma"
                className="h-8"
                onClick={() => aoIncluir(c)}
              >
                Incluir
              </Button>
            </li>
          ))}
        </ul>
      )}
    </>
  );
}
