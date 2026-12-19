import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";

import { useConcluidas, useEquipe, type Colaborador } from "../api/equipe";
import { filtrarPorNome } from "../rotulos";
import { CartaoDoColaborador } from "./cartao-do-colaborador";
import { NovoColaborador } from "./novo-colaborador";

// só admin vê o botão; o servidor recusa com 403 os outros papéis mesmo assim (spec 040, item 6)
export function TelaDaEquipe({ admin }: { admin: boolean }) {
  const [busca, setBusca] = useState("");
  const [convidando, setConvidando] = useState(false);
  const equipe = useEquipe();
  const ids = equipe.data?.map((pessoa) => pessoa.id) ?? [];
  const concluidas = useConcluidas(ids);
  const filtrada = filtrarPorNome(equipe.data ?? [], busca);
  return (
    <main className="min-w-0 space-y-6 p-2 md:p-4">
      <h1 className="sr-only">Equipe</h1>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <Busca valor={busca} aoMudar={setBusca} />
        {admin && (
          <Button onClick={() => setConvidando(true)}>
            Adicionar colaborador
          </Button>
        )}
      </div>
      {convidando && <NovoColaborador aoFechar={() => setConvidando(false)} />}
      <Corpo
        pendente={equipe.isPending}
        erro={equipe.isError}
        aoTentar={() => void equipe.refetch()}
        pessoas={filtrada}
        contagens={concluidas.data}
        contagemPendente={concluidas.isLoading}
        admin={admin}
      />
    </main>
  );
}

function Busca({
  valor,
  aoMudar,
}: {
  valor: string;
  aoMudar: (valor: string) => void;
}) {
  return (
    <div className="relative w-full sm:w-72">
      <IconeBusca />
      <Input
        type="search"
        aria-label="Buscar colaborador"
        placeholder="Buscar colaborador..."
        value={valor}
        onChange={(evento) => aoMudar(evento.target.value)}
        className="h-9 pl-9"
      />
    </div>
  );
}

function IconeBusca() {
  return (
    <svg
      viewBox="0 0 24 24"
      className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden
    >
      <circle cx="11" cy="11" r="8" />
      <path d="m21 21-4.3-4.3" />
    </svg>
  );
}

interface CorpoProps {
  pendente: boolean;
  erro: boolean;
  aoTentar: () => void;
  pessoas: readonly Colaborador[];
  contagens: Record<string, number> | undefined;
  contagemPendente: boolean;
  admin: boolean;
}

function Corpo({
  pendente,
  erro,
  aoTentar,
  pessoas,
  contagens,
  contagemPendente,
  admin,
}: CorpoProps) {
  if (pendente) return <Esqueletos />;
  if (erro) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar a equipe. Tente de novo."
        aoTentar={aoTentar}
      />
    );
  }
  if (pessoas.length === 0) {
    return (
      <p className="rounded-lg border bg-card py-16 text-center text-sm text-muted-foreground">
        Nenhum colaborador encontrado
      </p>
    );
  }
  return (
    <ul className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
      {pessoas.map((pessoa) => (
        <CartaoDoColaborador
          key={pessoa.id}
          pessoa={pessoa}
          concluidas={contagens?.[pessoa.id]}
          carregando={contagemPendente}
          admin={admin}
        />
      ))}
    </ul>
  );
}

function Esqueletos() {
  return (
    <Carregando rotulo="Carregando a equipe">
      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        {[0, 1, 2].map((indice) => (
          <Esqueleto key={indice} className="h-[76px] w-full" />
        ))}
      </div>
    </Carregando>
  );
}
