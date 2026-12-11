import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useEnviarMidia } from "../api/arquivos";
import { detalheDoErro } from "../api/problema";
import { formatarTamanho } from "../formatacao";
import { EscolherArquivo } from "./escolher-arquivo";
import { FormularioDeOrigem } from "./formulario-de-origem";

const LIMITE_MIDIA = 1024 * 1024 * 1024;
const LIMITE_TITULO = 160;
const ACEITA =
  "audio/mpeg,audio/mp4,audio/x-m4a,audio/ogg,audio/opus,audio/wav,audio/webm,video/mp4,video/webm,video/quicktime,.mp3,.m4a,.mp4,.ogg,.opus,.wav,.webm,.mov";
const GRANDE_DEMAIS = "O arquivo passa de 1 GB. Escolha um arquivo menor.";

// 422: o servidor diz que não é áudio nem vídeo; 413: passou do limite
function avisoDoErro(erro: unknown): string {
  if (ehStatus(erro, 422))
    return detalheDoErro(erro) ?? "O arquivo não é áudio nem vídeo.";
  if (ehStatus(erro, 413)) return GRANDE_DEMAIS;
  if (ehStatus(erro, 429))
    return "Muitos envios seguidos. Espere um minuto e tente de novo.";
  return "Não foi possível enviar o arquivo. Confira a conexão e tente de novo.";
}

interface Props {
  contatoId: string;
  aoTerminar: () => void;
}

// gravação de audiência, reunião ou depoimento: o servidor transcreve e o texto vira documento do processo
export function EnviarMidia({ contatoId, aoTerminar }: Props) {
  const enviar = useEnviarMidia(contatoId);
  const [arquivo, setArquivo] = useState<File | null>(null);
  const [titulo, setTitulo] = useState("");
  const grande = arquivo !== null && arquivo.size > LIMITE_MIDIA;
  const aviso = grande
    ? GRANDE_DEMAIS
    : enviar.isError
      ? avisoDoErro(enviar.error)
      : null;
  return (
    <FormularioDeOrigem
      rotulo="Enviar áudio ou vídeo"
      aviso={aviso}
      enviando={enviar.isPending}
      podeEnviar={arquivo !== null && !grande}
      acao={{ rotulo: "Enviar arquivo", enviando: "Enviando…" }}
      aoEnviar={() => {
        if (arquivo !== null)
          enviar.mutate(
            { arquivo, titulo: titulo.trim() },
            { onSuccess: aoTerminar },
          );
      }}
      aoCancelar={aoTerminar}
    >
      <CampoDoArquivo
        arquivo={arquivo}
        ocupado={enviar.isPending}
        aoEscolher={(escolhido) => {
          enviar.reset();
          setArquivo(escolhido);
        }}
      />
      <div className="space-y-1">
        <Label htmlFor="midia-titulo">Título (opcional)</Label>
        <Input
          id="midia-titulo"
          maxLength={LIMITE_TITULO}
          value={titulo}
          onChange={(e) => setTitulo(e.target.value)}
        />
      </div>
    </FormularioDeOrigem>
  );
}

interface PropsDoCampo {
  arquivo: File | null;
  ocupado: boolean;
  aoEscolher: (arquivo: File) => void;
}

function CampoDoArquivo({ arquivo, ocupado, aoEscolher }: PropsDoCampo) {
  return (
    <div className="flex flex-wrap items-center gap-3">
      <EscolherArquivo
        rotulo="Escolher arquivo"
        aceita={ACEITA}
        ocupado={ocupado}
        aoEscolher={aoEscolher}
      />
      <p className="min-w-0 truncate text-sm text-muted-foreground">
        {arquivo === null
          ? "MP3, M4A, MP4, OGG, WAV, WEBM ou MOV, até 1 GB"
          : `${arquivo.name} · ${formatarTamanho(arquivo.size)}`}
      </p>
    </div>
  );
}
