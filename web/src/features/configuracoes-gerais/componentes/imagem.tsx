import { useRef } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

const TIPOS = ["image/png", "image/jpeg", "image/webp"];
const MAXIMO = 2 * 1024 * 1024;

interface Mutacao<A> {
  mutate: (arg: A) => void;
  isPending: boolean;
  isError: boolean;
  error: unknown;
  reset: () => void;
}

interface Props {
  url?: string;
  textoVazio: string;
  rotulo: string;
  redonda?: boolean;
  enviar: Mutacao<File>;
  remover: Mutacao<void>;
  aviso: string | null;
  aoAvisar: (aviso: string | null) => void;
}

export function Imagem({
  url,
  textoVazio,
  rotulo,
  redonda,
  enviar,
  remover,
  aviso,
  aoAvisar,
}: Props) {
  const entrada = useRef<HTMLInputElement>(null);
  const aoEscolher = (arquivo: File | undefined) => {
    if (entrada.current) entrada.current.value = "";
    if (!arquivo) return;
    if (!TIPOS.includes(arquivo.type))
      return aoAvisar("Use uma imagem PNG, JPEG ou WebP.");
    if (arquivo.size > MAXIMO) return aoAvisar("A imagem passa de 2 MB.");
    aoAvisar(null);
    enviar.mutate(arquivo);
  };
  const erro = enviar.isError || remover.isError;
  const ocupado = enviar.isPending || remover.isPending;
  const forma = redonda ? "rounded-full" : "rounded-lg";
  return (
    <div className="flex items-center gap-4">
      {url ? (
        <img
          src={url}
          alt={rotulo}
          className={`size-16 object-cover ${forma} border`}
        />
      ) : (
        <span
          className={`grid size-16 place-items-center border bg-muted text-sm font-medium text-muted-foreground ${forma}`}
        >
          {textoVazio}
        </span>
      )}
      <div className="space-y-1">
        <div className="flex gap-2">
          <input
            ref={entrada}
            type="file"
            accept={TIPOS.join(",")}
            className="hidden"
            aria-label={rotulo}
            onChange={(e) => aoEscolher(e.target.files?.[0])}
          />
          <Button
            type="button"
            variante="contorno"
           
            disabled={ocupado}
            onClick={() => entrada.current?.click()}
          >
            {enviar.isPending ? "Enviando…" : url ? "Trocar" : "Enviar"}
          </Button>
          {url && (
            <Button
              type="button"
              variante="fantasma"
             
              disabled={ocupado}
              onClick={() => remover.mutate()}
            >
              Remover
            </Button>
          )}
        </div>
        <p className="text-xs text-muted-foreground">
          PNG, JPEG ou WebP, até 2 MB.
        </p>
        {(aviso ?? erro) && (
          <p role="alert" className="text-xs text-destructive">
            {aviso ??
              (ehStatus(enviar.error, 413)
                ? "A imagem passa de 2 MB."
                : "Não deu para salvar a imagem. Tente de novo.")}
          </p>
        )}
      </div>
    </div>
  );
}
