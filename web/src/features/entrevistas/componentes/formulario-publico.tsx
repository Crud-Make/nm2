import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";

import { useEnviarFoto } from "../api/candidatos";
import { erroDaFoto } from "../foto";
import { mensagemDoEnvio } from "../mensagens";
import type { CandidatoPublico } from "../rotulos";
import { SeletorDeFoto } from "./seletor-de-foto";

export function FormularioPublico(p: {
  token: string;
  dados: CandidatoPublico;
  aoEnviado: () => void;
}) {
  const enviar = useEnviarFoto(p.token);
  const [arquivo, setArquivo] = useState<File>();
  const [previa, setPrevia] = useState<string>();
  const [local, setLocal] = useState<string>();
  const submeter = (evento: FormEvent<HTMLFormElement>) => {
    evento.preventDefault();
    if (arquivo === undefined) {
      setLocal("Envie a foto com o nome e a assinatura");
      return;
    }
    const invalido = erroDaFoto(arquivo);
    setLocal(invalido);
    if (invalido === undefined) enviar.mutate(arquivo, { onSuccess: p.aoEnviado });
  };
  const erro = local ?? (enviar.isError ? mensagemDoEnvio(enviar.error) : undefined);
  return (
    <form noValidate onSubmit={submeter} className="space-y-4">
      <Cabecalho dados={p.dados} />
      <SeletorDeFoto
        previa={previa}
        erro={erro}
        aoEscolher={(foto) => escolher(foto, setArquivo, setPrevia)}
      />
      <Button type="submit" className="w-full" disabled={enviar.isPending || arquivo === undefined}>
        {enviar.isPending ? "Enviando..." : "Enviar foto"}
      </Button>
    </form>
  );
}

function escolher(
  foto: File | undefined,
  setArquivo: (arquivo: File | undefined) => void,
  setPrevia: (valor: string | undefined) => void,
) {
  setArquivo(foto);
  setPrevia(urlDaFoto(foto));
}

function urlDaFoto(foto: File | undefined): string | undefined {
  if (foto === undefined || typeof URL.createObjectURL !== "function") return undefined;
  try {
    return URL.createObjectURL(foto);
  } catch {
    return undefined;
  }
}

function Cabecalho({ dados }: { dados: CandidatoPublico }) {
  return (
    <div className="space-y-1 text-center">
      <h1 className="text-2xl font-semibold">Cadastro de entrevista</h1>
      <p className="text-sm text-muted-foreground">
        {dados.nome} · {dados.vaga}
      </p>
      <p className="text-sm text-muted-foreground">
        Envie uma foto com o seu nome escrito à mão e a sua assinatura.
      </p>
    </div>
  );
}
