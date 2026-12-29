import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha } from "@/ui/estado";
import { Input } from "@/ui/input";

import { useDefinirPastas, usePastasPermitidas } from "../api/drive-acervo";

const linkDaPasta = (id: string) => `https://drive.google.com/drive/folders/${id}`;

// spec 089, item 6: as pastas que a sincronização lê; o servidor devolve o nome lido no Drive
export function PastasDoCaco() {
  const q = usePastasPermitidas();
  const definir = useDefinirPastas();
  const atuais = q.data?.pastas ?? [];
  const salvar = (pastas: string[], depois?: () => void) =>
    definir.mutate(pastas, { onSuccess: depois });
  if (q.isPending)
    return (
      <p role="status" className="text-sm text-muted-foreground">
        Lendo as pastas…
      </p>
    );
  if (q.isLoadingError)
    return (
      <p role="alert" className="text-sm text-atencao">
        Não foi possível ler as pastas.{" "}
        <button type="button" className="underline" onClick={() => void q.refetch()}>
          Tentar de novo
        </button>
      </p>
    );
  return (
    <div className="space-y-3 text-sm">
      <AvisoDeFalha consulta={q} />
      <p className="text-muted-foreground">
        {atuais.length === 0
          ? "Nenhuma pasta escolhida: nada é importado do Drive. Cole o link de uma pasta para começar."
          : "A sincronização lê só estas pastas e as subpastas delas."}
      </p>
      <Lista pastas={atuais} ocupado={definir.isPending} aoSalvar={salvar} />
      {atuais.length < 20 && (
        <Adicionar
          ocupado={definir.isPending}
          aoAdicionar={(link, limpar) => salvar([...atuais.map((p) => p.id), link], limpar)}
        />
      )}
      {definir.isError && (
        <p role="alert" className="text-atencao">
          {definir.error.message}
        </p>
      )}
    </div>
  );
}

interface PropsDaLista {
  pastas: { id: string; nome: string }[];
  ocupado: boolean;
  aoSalvar: (pastas: string[]) => void;
}

function Lista({ pastas, ocupado, aoSalvar }: PropsDaLista) {
  if (pastas.length === 0) return null;
  return (
    <ul className="max-w-2xl divide-y border-y">
      {pastas.map((p) => (
        <li key={p.id} className="flex items-center justify-between gap-4 py-1.5">
          <a
            href={linkDaPasta(p.id)}
            target="_blank"
            rel="noopener noreferrer"
            className="truncate text-[#0045d5] hover:underline"
          >
            {p.nome}
          </a>
          <Button
            variante="contorno"
            className="h-8"
            disabled={ocupado}
            onClick={() => aoSalvar(pastas.filter((o) => o.id !== p.id).map((o) => o.id))}
          >
            Remover pasta
          </Button>
        </li>
      ))}
    </ul>
  );
}

// o campo só limpa quando o servidor aceitou a pasta (e devolveu o nome lido no Drive)
function Adicionar(p: {
  ocupado: boolean;
  aoAdicionar: (link: string, limpar: () => void) => void;
}) {
  const [novo, setNovo] = useState("");
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    if (novo.trim() !== "") p.aoAdicionar(novo.trim(), () => setNovo(""));
  };
  return (
    <form onSubmit={enviar} className="flex max-w-2xl gap-2">
      <Input
        aria-label="Link da pasta a permitir"
        placeholder="Link ou id da pasta"
        value={novo}
        onChange={(e) => setNovo(e.target.value)}
      />
      <Button type="submit" disabled={p.ocupado || novo.trim() === ""}>
        Salvar pasta
      </Button>
    </form>
  );
}
