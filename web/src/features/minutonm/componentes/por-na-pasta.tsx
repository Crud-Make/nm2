import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useModelos } from "../api/arquivos";
import { useCriarItem } from "../api/biblioteca";
import { useBuscarArtigos } from "../api/legislacao";
import { usePrompts } from "../api/prompts";
import { mensagemDaBiblioteca } from "../formatacao-da-biblioteca";

type Tipo = "modelo" | "prompt" | "legislacao";
type Novo =
  | { tipo: "modelo"; modeloId: string }
  | { tipo: "prompt"; promptId: string }
  | {
      tipo: "legislacao";
      artigo: { norma: string; numero: string };
    };

const TIPOS: [Tipo, string][] = [
  ["modelo", "Modelo de peça"],
  ["prompt", "Prompt"],
  ["legislacao", "Artigo de lei"],
];

// modelo, prompt e legislação só referenciam: o original continua onde está
export function PorNaPasta({ pastaId }: { pastaId: string }) {
  const criar = useCriarItem();
  const [tipo, setTipo] = useState<Tipo>("modelo");
  const por = (nome: string, novo: Novo) =>
    criar.mutate({
      item: { pastaId, nome: nome.slice(0, 160), ...novo },
      chave: crypto.randomUUID(),
    });
  return (
    <div className="space-y-2 rounded-lg border border-border p-3">
      <fieldset className="flex flex-wrap gap-4">
        <legend className="mb-1 text-sm font-medium">O que pôr na pasta</legend>
        {TIPOS.map(([valor, rotulo]) => (
          <label key={valor} className="flex items-center gap-2 text-sm">
            <input
              type="radio"
              checked={tipo === valor}
              onChange={() => setTipo(valor)}
            />
            {rotulo}
          </label>
        ))}
      </fieldset>
      {tipo === "modelo" && (
        <Modelos aoPor={(id, nome) => por(nome, { tipo, modeloId: id })} />
      )}
      {tipo === "prompt" && (
        <Prompts aoPor={(id, nome) => por(nome, { tipo, promptId: id })} />
      )}
      {tipo === "legislacao" && (
        <Artigos aoPor={(artigo, nome) => por(nome, { tipo, artigo })} />
      )}
      {criar.isSuccess && (
        <p role="status" className="text-sm text-muted-foreground">
          {criar.data.nome} entrou na pasta.
        </p>
      )}
      {criar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDaBiblioteca(criar.error, "pôr na pasta")}
        </p>
      )}
    </div>
  );
}

interface Opcao {
  id: string;
  nome: string;
}

function Lista({
  opcoes,
  vazio,
  aoPor,
}: {
  opcoes: Opcao[];
  vazio: string;
  aoPor: (id: string, nome: string) => void;
}) {
  if (opcoes.length === 0)
    return <p className="text-sm text-muted-foreground">{vazio}</p>;
  return (
    <ul className="divide-y border-y">
      {opcoes.map((o) => (
        <li
          key={o.id}
          className="flex items-center justify-between gap-2 py-1 text-sm"
        >
          <span className="truncate">{o.nome}</span>
          <Button
            variante="contorno"
            className="h-8"
            aria-label={`Pôr ${o.nome} na pasta`}
            onClick={() => aoPor(o.id, o.nome)}
          >
            Pôr na pasta
          </Button>
        </li>
      ))}
    </ul>
  );
}

function Modelos({ aoPor }: { aoPor: (id: string, nome: string) => void }) {
  const modelos = useModelos();
  if (modelos.isPending)
    return <p className="text-sm text-muted-foreground">Lendo os modelos…</p>;
  if (modelos.isError)
    return (
      <p role="alert" className="text-sm text-destructive">
        Não foi possível ler os modelos.
      </p>
    );
  return (
    <Lista
      opcoes={modelos.data}
      vazio="Nenhum modelo de peça cadastrado."
      aoPor={aoPor}
    />
  );
}

function Prompts({ aoPor }: { aoPor: (id: string, nome: string) => void }) {
  const prompts = usePrompts();
  if (prompts.isPending)
    return <p className="text-sm text-muted-foreground">Lendo os prompts…</p>;
  if (prompts.isError)
    return (
      <p role="alert" className="text-sm text-destructive">
        Não foi possível ler os prompts.
      </p>
    );
  return (
    <Lista
      opcoes={prompts.data}
      vazio="Nenhum prompt salvo. Crie na aba Prompts."
      aoPor={aoPor}
    />
  );
}

// a busca do acervo de legislação parte com 2 letras
function Artigos({
  aoPor,
}: {
  aoPor: (artigo: { norma: string; numero: string }, nome: string) => void;
}) {
  const [busca, setBusca] = useState("");
  const achados = useBuscarArtigos(busca, "");
  // o nome "CC Art. 186" serve de id na lista e acha o artigo de volta
  const artigos = new Map(
    (achados.data ?? []).map((a) => [`${a.norma} ${a.numero}`, a]),
  );
  const opcoes = [...artigos.keys()].map((nome) => ({ id: nome, nome }));
  return (
    <div className="space-y-2">
      <Input
        aria-label="Buscar artigo"
        placeholder="dano moral, art. 186"
        value={busca}
        onChange={(e) => setBusca(e.target.value)}
      />
      {achados.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível buscar na legislação.
        </p>
      )}
      {achados.isSuccess && (
        <Lista
          opcoes={opcoes}
          vazio="Nenhum artigo achado."
          aoPor={(id, nome) => {
            const artigo = artigos.get(id);
            if (artigo !== undefined)
              aoPor({ norma: artigo.norma, numero: artigo.numero }, nome);
          }}
        />
      )}
    </div>
  );
}
