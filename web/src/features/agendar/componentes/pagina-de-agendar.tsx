import { useQuery } from "@tanstack/react-query";

import { Esqueleto } from "@/ui/estado";

import { erroDoLink, opcoesDoLink } from "../api/agendar";
import { LinkIndisponivel } from "./avisos-do-link";
import { Agendamento } from "./agendamento";

// pública, aberta no celular por gente de toda idade: um passo por tela, alvo de toque grande.
// Nenhum cálculo de agenda aqui: dia, hora e "por extenso" vêm prontos do servidor.
export function PaginaDeAgendar({ token }: { token: string }) {
  return (
    <main className="flex min-h-dvh flex-col items-center bg-background px-4 py-8 text-foreground">
      <div className="w-full max-w-lg rounded-xl border border-border bg-card p-6">
        <Conteudo token={token} />
      </div>
    </main>
  );
}

function Conteudo({ token }: { token: string }) {
  const link = useQuery(opcoesDoLink(token));
  if (link.isPending) {
    return (
      <div role="status" aria-label="Buscando os horários livres" className="flex flex-col gap-3">
        <Esqueleto className="h-8 w-40" />
        <Esqueleto className="h-12 w-full" />
        <Esqueleto className="h-32 w-full" />
      </div>
    );
  }
  if (link.isError) return <LinkIndisponivel erro={erroDoLink(link.error)} />;
  if (link.data.situacao === "usado") {
    return <LinkIndisponivel erro="ja_usado" marcadoPara={link.data.marcadoPara?.rotulo} />;
  }
  return <Agendamento token={token} link={link.data} />;
}
