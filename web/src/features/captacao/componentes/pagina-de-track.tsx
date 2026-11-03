import { useState, type FormEvent } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useAbrirTrack, useEnviarTrack } from "../api/track";
import { mascararWhatsapp } from "../mascara";

interface Props {
  codigo: string;
  // troca de página; o teste passa um falso para não navegar
  aoRedirecionar?: (url: string) => void;
}

export function PaginaDeTrack({
  codigo,
  aoRedirecionar = (url) => window.location.assign(url),
}: Props) {
  const abrir = useAbrirTrack(codigo);
  return (
    <main className="mx-auto max-w-sm space-y-4 px-4 py-10">
      {abrir.isPending ? (
        <Carregando rotulo="Abrindo o link">
          <Esqueleto className="h-40 w-full" />
        </Carregando>
      ) : abrir.isError ? (
        <EstadoErro
          mensagem={
            ehStatus(abrir.error, 404)
              ? "Este link não existe ou foi desativado."
              : "Não foi possível processar sua solicitação."
          }
          aoTentar={() => void abrir.refetch()}
        />
      ) : (
        <Formulario
          codigo={codigo}
          escritorio={abrir.data.nomeEscritorio}
          aoRedirecionar={aoRedirecionar}
        />
      )}
    </main>
  );
}

interface PropsDoFormulario {
  codigo: string;
  escritorio: string;
  aoRedirecionar: (url: string) => void;
}

function Formulario({ codigo, escritorio, aoRedirecionar }: PropsDoFormulario) {
  const enviar = useEnviarTrack(codigo);
  const [nome, setNome] = useState("");
  const [fone, setFone] = useState("");
  const aoEnviar = (e: FormEvent) => {
    e.preventDefault();
    enviar.mutate(
      { nome: nome.trim(), whatsapp: `+${fone.replace(/\D/g, "")}` },
      { onSuccess: (url) => aoRedirecionar(url) },
    );
  };
  return (
    <form onSubmit={aoEnviar} className="space-y-4" aria-label="Iniciar conversa">
      <Cabecalho escritorio={escritorio} />
      <Campos
        nome={nome}
        fone={fone}
        setNome={setNome}
        setFone={setFone}
        travado={enviar.isPending}
      />
      {enviar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDeErro(enviar.error)}
        </p>
      )}
      <Button type="submit" className="w-full" disabled={enviar.isPending || enviar.isSuccess}>
        {enviar.isPending
          ? "Enviando…"
          : enviar.isSuccess
            ? "Abrindo o WhatsApp…"
            : "Iniciar conversa"}
      </Button>
    </form>
  );
}

function mensagemDeErro(erro: unknown): string {
  if (ehStatus(erro, 422)) return "Confira o nome e o WhatsApp com DDD.";
  if (ehStatus(erro, 429)) return "Muitas tentativas. Aguarde um pouco e tente de novo.";
  return "Erro ao enviar. Tente novamente.";
}

interface PropsDosCampos {
  nome: string;
  fone: string;
  setNome: (v: string) => void;
  setFone: (v: string) => void;
  travado: boolean;
}

function Campos({ nome, fone, setNome, setFone, travado }: PropsDosCampos) {
  return (
    <>
      <div className="space-y-1.5">
        <Label htmlFor="track-nome">Nome</Label>
        <Input
          id="track-nome"
          required
          placeholder="O seu nome completo"
          value={nome}
          onChange={(e) => setNome(e.target.value)}
          disabled={travado}
        />
      </div>
      <div className="space-y-1.5">
        <Label htmlFor="track-whatsapp">WhatsApp</Label>
        <Input
          id="track-whatsapp"
          required
          inputMode="tel"
          placeholder="+55 (11) 99999-9999"
          value={fone}
          onChange={(e) => setFone(mascararWhatsapp(e.target.value))}
          disabled={travado}
        />
      </div>
    </>
  );
}

function Cabecalho({ escritorio }: { escritorio: string }) {
  return (
    <div>
      <h1 className="text-lg font-semibold">{escritorio}</h1>
      <p className="text-sm text-muted-foreground">
        Preencha os seus dados para iniciar uma conversa.
      </p>
    </div>
  );
}
