import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { credenciaisInvalidas, useEntrar } from "../api/sessao";
import { mostrarAviso } from "../aviso";
import { salvarSenhaNoNavegador } from "../salvar-senha";

// Mesmo texto para senha errada e conta inexistente (spec 030, cenário 2); em português, pela decisão 004.
const MESMA_MENSAGEM = "E-mail ou senha incorretos.";

export function FormularioDeLogin({ aoEntrar }: { aoEntrar: () => void }) {
  const [email, setEmail] = useState("");
  const [senha, setSenha] = useState("");
  const entrada = useEntrar();

  function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault();
    const formulario = evento.currentTarget;
    entrada.mutate(
      { email, senha },
      { onSuccess: () => entrou(aoEntrar, formulario), onError: falhou },
    );
  }

  return (
    <form onSubmit={enviar} className="space-y-4">
      <Campo
        id="email"
        rotulo="Email"
        tipo="email"
        placeholder="seu@email.com"
        valor={email}
        aoMudar={setEmail}
        autoComplete="username"
      />
      <Campo
        id="password"
        rotulo="Senha"
        tipo="password"
        placeholder="••••••••"
        valor={senha}
        aoMudar={setSenha}
        autoComplete="current-password"
        minimo={6}
      />
      <BotaoEntrar entrando={entrada.isPending} />
    </form>
  );
}

function BotaoEntrar({ entrando }: { entrando: boolean }) {
  return (
    <Button
      type="submit"
      className="h-11 w-full px-8 shadow-[0_1px_2px_hsl(223_100%_58%/0.28),0_8px_18px_-10px_hsl(223_100%_58%/0.6)]"
      disabled={entrando}
    >
      {entrando && <Girando />}
      Entrar
    </Button>
  );
}

function entrou(aoEntrar: () => void, formulario: HTMLFormElement) {
  void salvarSenhaNoNavegador(formulario);
  mostrarAviso({ titulo: "Bem-vindo!", descricao: "Login realizado com sucesso." });
  aoEntrar();
}

function falhou(erro: Error) {
  mostrarAviso({
    titulo: "Erro ao fazer login",
    descricao: credenciaisInvalidas(erro)
      ? MESMA_MENSAGEM
      : "Não foi possível entrar agora. Tente de novo em instantes.",
    erro: true,
  });
}

function Girando() {
  return (
    <svg className="mr-2 h-4 w-4 animate-spin" viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <path
        d="M21 12a9 9 0 1 1-6.219-8.56"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
      />
    </svg>
  );
}

function Campo({
  id,
  rotulo,
  tipo,
  placeholder,
  valor,
  aoMudar,
  autoComplete,
  minimo,
}: {
  id: string;
  rotulo: string;
  tipo: "email" | "password";
  placeholder: string;
  valor: string;
  aoMudar: (valor: string) => void;
  autoComplete: string;
  minimo?: number;
}) {
  return (
    <div className="space-y-2">
      <Label htmlFor={id}>{rotulo}</Label>
      <Input
        id={id}
        name={id}
        type={tipo}
        placeholder={placeholder}
        value={valor}
        required
        minLength={minimo}
        autoComplete={autoComplete}
        className="bg-background"
        onChange={(evento) => aoMudar(evento.target.value)}
      />
    </div>
  );
}
