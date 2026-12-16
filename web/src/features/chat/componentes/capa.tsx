import { useEffect, useRef, useState } from "react";

import { Button } from "@/ui/button";

import { CAPA_MAX, urlDaCapa, useTrocarCapa } from "../api/anexos";
import type { ConversaChat } from "../api/chat";
import { textoDoErro } from "../formatacao";

// só imagem, até 3 MB (spec 041, item 9); o servidor confere pelos bytes
export function conferirCapa(arquivo: File): string | undefined {
  if (!arquivo.type.startsWith("image/"))
    return "A capa precisa ser uma imagem (JPG ou PNG).";
  if (arquivo.size > CAPA_MAX) return "A capa pode ter até 3 MB.";
  return undefined;
}

// a prévia nasce no evento de escolha; a URL anterior é solta ao trocar e ao sair
function usePrevia() {
  const [url, setUrl] = useState<string>();
  const atual = useRef<string>(undefined);
  useEffect(
    () => () => {
      if (atual.current) URL.revokeObjectURL(atual.current);
    },
    [],
  );
  const trocar = (f: File | undefined) => {
    if (atual.current) URL.revokeObjectURL(atual.current);
    atual.current = f && URL.createObjectURL(f);
    setUrl(atual.current);
  };
  return { url, trocar };
}

// campo da capa no formulário de grupo e canal: escolhe aqui, envia depois de criar
export function CampoDaCapa(p: { aoEscolher: (f?: File) => void }) {
  const [erro, setErro] = useState<string>();
  const previa = usePrevia();
  return (
    <div className="space-y-1.5 text-xs text-muted-foreground">
      <label className="block">
        Capa (opcional)
        <input
          type="file"
          accept="image/jpeg,image/png"
          className="mt-1.5 block w-full text-xs"
          onChange={(e) => {
            const f = e.target.files?.[0];
            const motivo = f && conferirCapa(f);
            const valida = motivo === undefined ? f : undefined;
            setErro(motivo);
            previa.trocar(valida);
            p.aoEscolher(valida);
          }}
        />
      </label>
      {previa.url && (
        <img
          src={previa.url}
          alt="Prévia da capa"
          className="h-16 w-16 rounded-md object-cover"
        />
      )}
      {erro !== undefined && (
        <p role="alert" className="text-destructive">
          {erro}
        </p>
      )}
    </div>
  );
}

function EscolherImagem(p: {
  ocupado: boolean;
  aoEscolher: (f: File) => void;
}) {
  const campo = useRef<HTMLInputElement>(null);
  return (
    <>
      <input
        ref={campo}
        type="file"
        accept="image/jpeg,image/png"
        aria-label="Imagem da capa"
        className="hidden"
        onChange={(e) => {
          const f = e.target.files?.[0];
          if (f) p.aoEscolher(f);
          e.target.value = "";
        }}
      />
      <Button
        variante="contorno"
        className="h-8 w-full text-xs"
        disabled={p.ocupado}
        onClick={() => campo.current?.click()}
      >
        {p.ocupado ? "Enviando capa..." : "Trocar capa"}
      </Button>
    </>
  );
}

// capa no painel: mostra a atual e troca (PUT .../capa)
export function TrocarCapa({ conversa }: { conversa: ConversaChat }) {
  const trocar = useTrocarCapa(conversa.id);
  const [aviso, setAviso] = useState<string>();
  const escolher = (f: File) => {
    const motivo = conferirCapa(f);
    setAviso(motivo);
    if (motivo === undefined) trocar.mutate(f);
  };
  return (
    <div className="space-y-2">
      {conversa.temCapa === true && (
        <img
          src={urlDaCapa(conversa.id, conversa.atualizadaEm)}
          alt={`Capa de ${conversa.nome}`}
          className="h-20 w-20 rounded-md object-cover"
        />
      )}
      <EscolherImagem ocupado={trocar.isPending} aoEscolher={escolher} />
      {(aviso !== undefined || trocar.isError) && (
        <p role="alert" className="text-xs text-destructive">
          {aviso ??
            textoDoErro(
              trocar.error,
              "Não foi possível trocar a capa. Tente de novo.",
            )}
        </p>
      )}
    </div>
  );
}
