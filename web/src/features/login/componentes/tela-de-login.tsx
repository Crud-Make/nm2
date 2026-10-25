import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { credenciaisInvalidas, useEntrar } from "../api/sessao";

// computador: painel da marca à esquerda e o formulário à direita; celular: só o formulário
export function TelaDeLogin({ aoEntrar }: { aoEntrar: () => void }) {
  return (
    <main className="grid min-h-svh bg-background lg:grid-cols-[minmax(0,5fr)_minmax(0,6fr)]">
      <PainelDaMarca />
      <section className="flex items-center justify-center px-6 py-12">
        <div className="w-full max-w-sm">
          <div className="mb-10 flex items-center gap-3 lg:hidden">
            <Monograma tamanho="size-10 text-sm" />
            <p className="font-semibold tracking-tight">NM Atendimento</p>
          </div>
          <h1 className="text-2xl font-semibold tracking-tight">Entrar</h1>
          <p className="mt-2 mb-8 text-sm text-muted-foreground">
            Use o e-mail e a senha que o escritório cadastrou para você.
          </p>
          <FormularioDeLogin aoEntrar={aoEntrar} />
        </div>
      </section>
    </main>
  );
}

function PainelDaMarca() {
  return (
    <aside className="hidden flex-col justify-between bg-marca p-12 text-marca-texto lg:flex">
      <Monograma tamanho="size-12 text-base" />
      <div className="max-w-md">
        <p className="text-4xl leading-tight font-semibold tracking-tight">
          O atendimento do escritório, num lugar só.
        </p>
        <p className="mt-4 text-marca-suave">
          WhatsApp, Instagram e os leads do site chegam aqui. O atendimento automático responde e
          chama você quando precisa.
        </p>
      </div>
      <p className="text-sm text-marca-suave">NM Atendimento</p>
    </aside>
  );
}

function Monograma({ tamanho }: { tamanho: string }) {
  return (
    <span
      aria-hidden
      className={`grid ${tamanho} place-items-center rounded-lg bg-primary font-semibold text-primary-foreground`}
    >
      NM
    </span>
  );
}

function FormularioDeLogin({ aoEntrar }: { aoEntrar: () => void }) {
  const [email, setEmail] = useState("");
  const [senha, setSenha] = useState("");
  const entrada = useEntrar();

  function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault();
    entrada.mutate({ email, senha }, { onSuccess: aoEntrar });
  }

  return (
    <form onSubmit={enviar} className="space-y-5">
      <div className="space-y-2">
        <Label htmlFor="email">E-mail</Label>
        <Input
          id="email"
          type="email"
          autoComplete="username"
          required
          className="h-11"
          value={email}
          onChange={(evento) => setEmail(evento.target.value)}
        />
      </div>
      <CampoDeSenha senha={senha} aoMudar={setSenha} />
      {entrada.isError && <MensagemDeErro erro={entrada.error} />}
      <Button type="submit" className="h-11 w-full" disabled={entrada.isPending}>
        {entrada.isPending ? "Entrando…" : "Entrar"}
      </Button>
    </form>
  );
}

function CampoDeSenha({ senha, aoMudar }: { senha: string; aoMudar: (senha: string) => void }) {
  const [ver, setVer] = useState(false);
  return (
    <div className="space-y-2">
      <Label htmlFor="senha">Senha</Label>
      <div className="relative">
        <Input
          id="senha"
          type={ver ? "text" : "password"}
          autoComplete="current-password"
          required
          className="h-11 pr-20"
          value={senha}
          onChange={(evento) => aoMudar(evento.target.value)}
        />
        <button
          type="button"
          onClick={() => setVer(!ver)}
          aria-pressed={ver}
          className="absolute inset-y-0 right-0 px-3 text-xs font-medium text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
        >
          {ver ? "Esconder" : "Mostrar"}
        </button>
      </div>
    </div>
  );
}

function MensagemDeErro({ erro }: { erro: Error }) {
  return (
    <p role="alert" className="text-sm text-destructive">
      {credenciaisInvalidas(erro)
        ? "E-mail ou senha incorretos."
        : "Não foi possível entrar agora. Tente de novo em instantes."}
    </p>
  );
}
