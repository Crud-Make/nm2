import { cn } from "cn";
import type { CSSProperties } from "react";

import { AvatarDaPessoa } from "@/ui/avatar-da-pessoa";

import type { PessoaDoRanking } from "../api/ranking";

// ouro, prata e bronze (spec 097, item 4): só no anel do avatar e no troféu, nunca como fundo
export const MEDALHA = ["#d4a72c", "#a8b3c1", "#b87333"] as const;
// ordem na tela: 2º à esquerda, 1º no centro, 3º à direita
const ORDEM = [1, 0, 2] as const;
const DEGRAU = ["h-6", "h-[18px]", "h-3.5"] as const;

export function pontos(total: number) {
  return `${total} ${total === 1 ? "pt" : "pts"}`;
}

export function primeiroNome(nome: string) {
  return nome.trim().split(/\s+/)[0] ?? nome;
}

export function anel(cor: string): CSSProperties {
  return { boxShadow: `0 0 0 1.5px var(--card), 0 0 0 3px ${cor}` };
}

export function Trofeu({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 16 16" aria-hidden focusable="false" className={className}>
      <path d="M4.5 2h7v3.2a3.5 3.5 0 0 1-7 0z" fill={MEDALHA[0]} />
      <path
        d="M4.6 3.2H2.6v.8a2.4 2.4 0 0 0 2.3 2.4M11.4 3.2h2v.8a2.4 2.4 0 0 1-2.3 2.4"
        fill="none"
        stroke={MEDALHA[0]}
        strokeWidth={1.1}
      />
      <rect x={7.2} y={8.4} width={1.6} height={2.6} fill={MEDALHA[0]} />
      <rect x={5} y={11} width={6} height={2.2} rx={0.6} fill="#9a7516" />
    </svg>
  );
}

function Degrau({ posicao }: { posicao: number }) {
  return (
    <div
      className={cn("podio-degrau relative w-full", DEGRAU[posicao])}
      style={{ animationDelay: `${posicao * 60}ms` }}
    >
      <span className="podio-topo absolute inset-x-0 -top-1 h-1" />
      <span
        aria-hidden
        className="podio-numero grid h-full place-items-center text-xs leading-none font-bold tabular-nums"
      >
        {posicao + 1}
      </span>
    </div>
  );
}

function Rosto({ pessoa, posicao }: { pessoa?: PessoaDoRanking; posicao: number }) {
  const tamanho = posicao === 0 ? 26 : 22;
  if (pessoa === undefined) {
    return (
      <span className="block rounded-full bg-muted" style={{ width: tamanho, height: tamanho }} />
    );
  }
  return (
    <span className="relative block">
      {posicao === 0 && <Trofeu className="absolute -top-3 left-1/2 size-3 -translate-x-1/2" />}
      <AvatarDaPessoa
        nome={pessoa.nome}
        fotoUrl={pessoa.fotoUrl}
        avatar={pessoa.avatar}
        tamanho={tamanho}
        decorativo
        className="block"
        classeDasIniciais="text-[10px]"
      />
      <span
        className="absolute inset-0 rounded-full"
        style={anel(MEDALHA[posicao] ?? MEDALHA[2])}
      />
    </span>
  );
}

function Lugar({ pessoa, posicao }: { pessoa?: PessoaDoRanking; posicao: number }) {
  return (
    <li
      className="podio-lugar flex min-w-0 flex-1 flex-col items-center gap-0.5"
      style={{ animationDelay: `${120 + posicao * 80}ms` }}
    >
      {pessoa && (
        <span className="sr-only">
          {`${posicao + 1}º lugar: ${pessoa.nome}, ${pessoa.total} pontos`}
        </span>
      )}
      <span aria-hidden className="flex w-full flex-col items-center">
        <Rosto pessoa={pessoa} posicao={posicao} />
        <span className="mt-0.5 h-3 max-w-full truncate text-[10px] leading-3 text-texto-2">
          {pessoa ? primeiroNome(pessoa.nome) : ""}
        </span>
        <span
          className={cn(
            "h-3.5 rounded-full px-1.5 text-[9px] leading-3.5 font-medium tabular-nums",
            pessoa && "podio-pilula",
          )}
        >
          {pessoa ? pontos(pessoa.total) : ""}
        </span>
      </span>
      <Degrau posicao={posicao} />
    </li>
  );
}

// três primeiros; faltando gente, o lugar fica com a carinha cinza
export function Podio({ pessoas }: { pessoas: readonly PessoaDoRanking[] }) {
  return (
    <ol className="flex items-end gap-0.5 pt-3">
      {ORDEM.map((posicao) => (
        <Lugar key={posicao} pessoa={pessoas[posicao]} posicao={posicao} />
      ))}
    </ol>
  );
}
