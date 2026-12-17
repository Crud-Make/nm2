import { useState, type FormEvent, type ReactNode } from "react";

import { ehStatus } from "@/api/erro";

import {
  useCriarInforme,
  useEncerrarInforme,
  useInformes,
  type Informe,
} from "../api/informes";
import { diaEHora } from "../formatacao";
import "./informe-da-equipe.css";

const LIMITE = 500;

// faixa: Midnight Navy no claro, Royal Deep Blue no escuro (destaca do fundo navy da página)
const FAIXA =
  "informe-entra relative overflow-hidden rounded-lg border-l-4 border-t border-[#0045d5] bg-[#00041c] px-5 py-4 text-white dark:bg-[#001b7f]";
const BOTAO_CLARO =
  "rounded-md bg-white px-3 py-1.5 text-sm font-medium text-[#00041c] hover:bg-[#9dd5fa] focus-visible:outline-2 focus-visible:outline-[#349dff] disabled:opacity-60";
const BOTAO_LINHA =
  "rounded-md border border-[#9dd5fa]/40 px-3 py-1.5 text-sm text-[#9dd5fa] hover:border-[#9dd5fa] hover:text-white focus-visible:outline-2 focus-visible:outline-[#349dff] disabled:opacity-60";

function quando(iso: string): string {
  return diaEHora(iso).replace(",", "");
}

function erroDoEnvio(erro: unknown): string {
  if (ehStatus(erro, 422)) return "O informe precisa ter de 1 a 500 caracteres.";
  if (ehStatus(erro, 403)) return "Só o admin escreve informes.";
  return "Não foi possível publicar o informe. Tente de novo.";
}

function Rotulo({ children }: { children?: ReactNode }) {
  return (
    <div className="flex items-center justify-between gap-3">
      <p className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-[#9dd5fa]">
        <span
          aria-hidden
          className="informe-ponto size-2 rounded-full bg-[#349dff]"
        />
        Informe da equipe
      </p>
      {children}
    </div>
  );
}

function Encerrar({ id }: { id: string }) {
  const [confirmando, setConfirmando] = useState(false);
  const encerrar = useEncerrarInforme();
  if (!confirmando) {
    return (
      <button
        type="button"
        className={BOTAO_LINHA}
        onClick={() => setConfirmando(true)}
      >
        Encerrar
      </button>
    );
  }
  return (
    <div className="flex items-center gap-2 text-sm text-[#9dd5fa]">
      <span>
        {encerrar.isError
          ? "Não foi possível encerrar."
          : "Encerrar este informe?"}
      </span>
      <button
        type="button"
        className={BOTAO_CLARO}
        disabled={encerrar.isPending}
        onClick={() => encerrar.mutate(id)}
      >
        Sim
      </button>
      <button
        type="button"
        className={BOTAO_LINHA}
        onClick={() => setConfirmando(false)}
      >
        Não
      </button>
    </div>
  );
}

function Item({ informe, admin }: { informe: Informe; admin: boolean }) {
  const autor = informe.autorNome.trim() === "" ? "Equipe" : informe.autorNome;
  return (
    <li className="informe-entra flex flex-wrap items-end justify-between gap-3 border-t border-[#9dd5fa]/15 pt-3 first:border-t-0 first:pt-0">
      <div className="min-w-0 flex-1">
        <p className="text-lg font-semibold leading-snug break-words text-white">
          {informe.texto}
        </p>
        <p className="mt-1 text-xs text-[#9dd5fa]/70 tabular-nums">
          {autor} · {quando(informe.criadoEm)}
        </p>
      </div>
      {admin ? <Encerrar id={informe.id} /> : null}
    </li>
  );
}

function Rodape(p: {
  tamanho: number;
  bloqueado: boolean;
  publicando: boolean;
  aoFechar: () => void;
}) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-2">
      <span
        id="informe-contador"
        className="text-xs text-[#9dd5fa]/70 tabular-nums"
      >
        {p.tamanho}/{LIMITE}
      </span>
      <div className="flex gap-2">
        <button type="button" className={BOTAO_LINHA} onClick={p.aoFechar}>
          Cancelar
        </button>
        <button type="submit" className={BOTAO_CLARO} disabled={p.bloqueado}>
          {p.publicando ? "Publicando" : "Publicar informe"}
        </button>
      </div>
    </div>
  );
}

function Escrever({ aoFechar }: { aoFechar: () => void }) {
  const [texto, setTexto] = useState("");
  const criar = useCriarInforme();
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    criar.mutate(texto.trim(), { onSuccess: aoFechar });
  };
  const vazio = texto.trim() === "";
  return (
    <form onSubmit={enviar} className="mt-3 space-y-2">
      <label htmlFor="informe-texto" className="sr-only">
        Texto do informe
      </label>
      <textarea
        id="informe-texto"
        value={texto}
        maxLength={LIMITE}
        rows={3}
        autoFocus
        onChange={(e) => setTexto(e.target.value)}
        placeholder="Ex.: Equipe, fazer com prioridade o habeas corpus do Fernando"
        aria-invalid={criar.isError}
        aria-describedby="informe-contador"
        className="w-full resize-y rounded-md border border-[#9dd5fa]/30 bg-white/5 px-3 py-2 text-base text-white placeholder:text-[#9dd5fa]/50 focus-visible:border-[#349dff] focus-visible:outline-none"
      />
      <Rodape
        tamanho={texto.length}
        bloqueado={vazio || criar.isPending}
        publicando={criar.isPending}
        aoFechar={aoFechar}
      />
      {criar.isError ? (
        <p role="alert" className="text-sm text-red-300">
          {erroDoEnvio(criar.error)}
        </p>
      ) : null}
    </form>
  );
}

function FaixaDoAdmin({ informes }: { informes: Informe[] }) {
  const [escrevendo, setEscrevendo] = useState(false);
  const botao = escrevendo ? null : (
    <button
      type="button"
      className={BOTAO_CLARO}
      onClick={() => setEscrevendo(true)}
    >
      Escrever informe
    </button>
  );
  return (
    <section aria-label="Informe da equipe" className={FAIXA}>
      <Rotulo>{botao}</Rotulo>
      {informes.length === 0 && !escrevendo ? (
        <p className="mt-2 text-sm text-[#9dd5fa]/80">
          Nenhum informe para a equipe
        </p>
      ) : null}
      {escrevendo ? <Escrever aoFechar={() => setEscrevendo(false)} /> : null}
      <Lista informes={informes} admin />
    </section>
  );
}

function Lista({ informes, admin }: { informes: Informe[]; admin: boolean }) {
  if (informes.length === 0) return null;
  return (
    <ul className="mt-3 space-y-3">
      {informes.slice(0, 3).map((i) => (
        <Item key={i.id} informe={i} admin={admin} />
      ))}
    </ul>
  );
}

function ErroDoAdmin({ tentar }: { tentar: () => void }) {
  return (
    <section aria-label="Informe da equipe" className={FAIXA}>
      <Rotulo />
      <p
        role="alert"
        className="mt-2 flex flex-wrap items-center gap-3 text-sm text-[#9dd5fa]"
      >
        Não foi possível carregar os informes
        <button type="button" className={BOTAO_LINHA} onClick={tentar}>
          Tentar de novo
        </button>
      </p>
    </section>
  );
}

// Faixa do topo do Meu Painel (spec 088, Escopo 1): o admin escreve e encerra; o atendente só lê.
export function InformeDaEquipe({ admin }: { admin: boolean }) {
  const informes = useInformes();
  if (informes.isPending) {
    return admin ? (
      <div
        aria-hidden
        className="h-16 animate-pulse rounded-lg bg-[#00041c]/10"
      />
    ) : null;
  }
  if (informes.isError)
    return admin ? (
      <ErroDoAdmin tentar={() => void informes.refetch()} />
    ) : null;
  if (admin) return <FaixaDoAdmin informes={informes.data} />;
  if (informes.data.length === 0) return null;
  return (
    <section aria-label="Informe da equipe" className={FAIXA}>
      <Rotulo />
      <Lista informes={informes.data} admin={false} />
    </section>
  );
}
