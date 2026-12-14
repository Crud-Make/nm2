import { useDeferredValue, useState } from "react";

import { ehStatus } from "@/api/erro";
import { Input } from "@/ui/input";

import {
  useBuscarContatos,
  useDesligarContato,
  useLigarContato,
  type Pasta,
} from "../api/pasta";

const CANAL: Record<string, string> = {
  whatsapp: "WhatsApp",
  instagram: "Instagram",
};

// a pasta liga a 0..n contatos do WhatsApp ou Instagram (cenário 19)
export function ContatosDaPasta({ pasta }: { pasta: Pasta }) {
  const desligar = useDesligarContato(pasta.id);
  return (
    <section aria-labelledby="titulo-contatos" className="space-y-2">
      <h2 id="titulo-contatos" className="text-sm font-semibold">
        WhatsApp e Instagram
      </h2>
      {pasta.contatos.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          Nenhum contato ligado a esta pasta
        </p>
      ) : (
        <ul className="divide-y rounded-lg border">
          {pasta.contatos.map((c) => (
            <li
              key={c.id}
              className="flex items-center gap-2 px-3 py-2 text-sm"
            >
              <span className="min-w-0 flex-1 truncate">{c.nome}</span>
              <span className="text-xs text-muted-foreground">
                {CANAL[c.canal] ?? c.canal}
              </span>
              <button
                type="button"
                disabled={desligar.isPending}
                onClick={() => desligar.mutate(c.id)}
                className="rounded-md px-2 py-1 text-xs text-muted-foreground hover:bg-pairar hover:text-foreground"
              >
                Desligar
              </button>
            </li>
          ))}
        </ul>
      )}
      {desligar.isError && (
        <p role="alert" className="text-xs text-destructive">
          Não foi possível desligar o contato. Tente de novo.
        </p>
      )}
      <LigarContato pasta={pasta} />
    </section>
  );
}

function LigarContato({ pasta }: { pasta: Pasta }) {
  const [busca, setBusca] = useState("");
  const termo = useDeferredValue(busca.trim());
  const achados = useBuscarContatos(termo);
  const ligar = useLigarContato(pasta.id);
  const ligados = new Set(pasta.contatos.map((c) => c.id));
  const opcoes = (achados.data ?? []).filter((c) => !ligados.has(c.id));
  return (
    <div className="max-w-md space-y-1">
      <Input
        value={busca}
        onChange={(e) => setBusca(e.target.value)}
        placeholder="Ligar a um contato: digite o nome"
        aria-label="Buscar contato para ligar"
        className="h-9"
      />
      <AvisoDaBusca busca={achados} termo={termo} vazio={opcoes.length === 0} />
      <ContatosAchados
        opcoes={opcoes}
        pendente={ligar.isPending}
        aoLigar={(id) => ligar.mutate(id, { onSuccess: () => setBusca("") })}
      />
      {ligar.isError && (
        <p role="alert" className="text-xs text-destructive">
          {ehStatus(ligar.error, 409)
            ? "Este contato já está em outra pasta"
            : "Não foi possível ligar o contato. Tente de novo."}
        </p>
      )}
    </div>
  );
}

interface PropsDosAchados {
  opcoes: { id: string; nome: string; canal: string }[];
  pendente: boolean;
  aoLigar: (id: string) => void;
}

function ContatosAchados({ opcoes, pendente, aoLigar }: PropsDosAchados) {
  if (opcoes.length === 0) return null;
  return (
    <ul
      aria-label="Contatos encontrados"
      className="divide-y rounded-lg border"
    >
      {opcoes.map((c) => (
        <li key={c.id}>
          <button
            type="button"
            disabled={pendente}
            onClick={() => aoLigar(c.id)}
            className="flex w-full items-center gap-2 px-3 py-2 text-left text-sm hover:bg-pairar"
          >
            <span className="flex-1 truncate">{c.nome}</span>
            <span className="text-xs text-muted-foreground">
              {CANAL[c.canal] ?? c.canal}
            </span>
          </button>
        </li>
      ))}
    </ul>
  );
}

interface PropsDoAviso {
  busca: { isError: boolean; isPending: boolean; isSuccess: boolean };
  termo: string;
  vazio: boolean;
}

function AvisoDaBusca({ busca, termo, vazio }: PropsDoAviso) {
  if (busca.isError) {
    return (
      <p role="alert" className="text-xs text-destructive">
        Não foi possível buscar contatos. Tente de novo.
      </p>
    );
  }
  let texto: string | undefined;
  if (termo.length >= 2 && busca.isPending) texto = "Buscando contatos";
  else if (busca.isSuccess && vazio) texto = "Nenhum contato com esse nome";
  return texto === undefined ? null : (
    <p className="text-xs text-muted-foreground">{texto}</p>
  );
}
