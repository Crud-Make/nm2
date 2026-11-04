import { useState, type FormEvent, type ReactNode } from "react";

import { ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useCadastrar, type NovoCandidato } from "../api/candidatos";
import { LinkCriado } from "./link-criado";

export type Campo = "nome" | "vaga" | "whatsapp" | "email" | "geral";
export type ErroDoCampo = { campo: Campo; texto: string };

interface Rascunho {
  nome: string;
  vaga: string;
  whatsapp: string;
  email: string;
  notas: string;
}

export function erroDoCadastro(dados: Rascunho): ErroDoCampo | undefined {
  if (dados.nome === "") return { campo: "nome", texto: "Informe o nome" };
  if (dados.vaga === "") return { campo: "vaga", texto: "Informe a vaga" };
  if (dados.whatsapp === "") return { campo: "whatsapp", texto: "Informe o celular" };
  if (dados.email !== "" && !dados.email.includes("@")) {
    return { campo: "email", texto: "O e-mail precisa ter @" };
  }
  return undefined;
}

export function corpoDoCadastro(dados: Rascunho): NovoCandidato {
  return {
    nome: dados.nome,
    vaga: dados.vaga,
    whatsapp: dados.whatsapp,
    ...(dados.email === "" ? {} : { email: dados.email }),
    ...(dados.notas === "" ? {} : { notas: dados.notas }),
  };
}

function ler(dados: FormData): Rascunho {
  return {
    nome: String(dados.get("nome") ?? "").trim(),
    vaga: String(dados.get("vaga") ?? "").trim(),
    whatsapp: String(dados.get("whatsapp") ?? "").trim(),
    email: String(dados.get("email") ?? "").trim(),
    notas: String(dados.get("notas") ?? "").trim(),
  };
}

function erroDoServidor(erro: unknown): ErroDoCampo {
  if (erro instanceof ErroDaApi && erro.titulo !== undefined && [422, 429].includes(erro.status)) {
    return { campo: erro.status === 422 ? "whatsapp" : "geral", texto: erro.titulo };
  }
  return {
    campo: "geral",
    texto: "Não foi possível cadastrar. Confira a conexão e tente de novo.",
  };
}

export function Cadastro({ aoFechar }: { aoFechar: () => void }) {
  const cadastrar = useCadastrar();
  const [local, setLocal] = useState<ErroDoCampo>();
  const enviar = (evento: FormEvent<HTMLFormElement>) => {
    evento.preventDefault();
    const dados = ler(new FormData(evento.currentTarget));
    const invalido = erroDoCadastro(dados);
    setLocal(invalido);
    if (invalido === undefined) cadastrar.mutate(corpoDoCadastro(dados));
  };
  const erro = local ?? (cadastrar.isError ? erroDoServidor(cadastrar.error) : undefined);
  return (
    <div className="fixed inset-0 z-50 grid place-items-center bg-black/40 p-4">
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-cadastro"
        tabIndex={-1}
        onKeyDown={(evento) => {
          if (evento.key === "Escape" && cadastrar.data === undefined) aoFechar();
        }}
        className="max-h-full w-full max-w-md overflow-y-auto rounded-xl border bg-card p-5 shadow-flutuante"
      >
        {cadastrar.data === undefined ? (
          <Formulario
            aoEnviar={enviar}
            aoFechar={aoFechar}
            pendente={cadastrar.isPending}
            erro={erro}
          />
        ) : (
          <LinkCriado criado={cadastrar.data} aoFechar={aoFechar} />
        )}
      </div>
    </div>
  );
}

function Formulario(p: {
  aoEnviar: (evento: FormEvent<HTMLFormElement>) => void;
  aoFechar: () => void;
  pendente: boolean;
  erro: ErroDoCampo | undefined;
}) {
  const msg = (campo: Campo) => (p.erro?.campo === campo ? p.erro.texto : undefined);
  return (
    <form noValidate onSubmit={p.aoEnviar} className="space-y-4">
      <h2 id="titulo-cadastro" className="font-semibold">
        Cadastrar candidato
      </h2>
      <Campos msg={msg} />
      {msg("geral") !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {msg("geral")}
        </p>
      )}
      <div className="flex justify-end gap-2">
        <Button variante="contorno" onClick={p.aoFechar}>
          Cancelar
        </Button>
        <Button type="submit" disabled={p.pendente}>
          {p.pendente ? "Cadastrando..." : "Cadastrar candidato"}
        </Button>
      </div>
    </form>
  );
}

function Campos({ msg }: { msg: (campo: Campo) => string | undefined }) {
  return (
    <>
      <Campo rotulo="Nome" erro={msg("nome")}>
        <Input name="nome" autoFocus maxLength={120} aria-invalid={msg("nome") !== undefined} />
      </Campo>
      <Campo rotulo="Vaga" erro={msg("vaga")}>
        <Input name="vaga" maxLength={120} aria-invalid={msg("vaga") !== undefined} />
      </Campo>
      <Campo rotulo="Celular" erro={msg("whatsapp")}>
        <Input
          name="whatsapp"
          inputMode="tel"
          maxLength={20}
          placeholder="11 99999-0000"
          aria-invalid={msg("whatsapp") !== undefined}
        />
      </Campo>
      <Campo rotulo="E-mail" erro={msg("email")}>
        <Input
          name="email"
          type="email"
          maxLength={254}
          aria-invalid={msg("email") !== undefined}
        />
      </Campo>
      <Campo rotulo="Notas">
        <textarea
          name="notas"
          rows={3}
          maxLength={2000}
          className="w-full rounded-lg border border-input bg-card px-3 py-2 text-sm"
        />
      </Campo>
    </>
  );
}

function Campo({ rotulo, erro, children }: { rotulo: string; erro?: string; children: ReactNode }) {
  return (
    <label className="block space-y-1.5">
      <span className="text-xs text-muted-foreground">{rotulo}</span>
      {children}
      {erro !== undefined && (
        <span role="alert" className="block text-xs text-destructive">
          {erro}
        </span>
      )}
    </label>
  );
}
