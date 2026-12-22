import { cn } from "cn";
import { useState, type CSSProperties } from "react";

import { AvatarIlustrado } from "./avatar-ilustrado";
import { desenhoDoAvatar } from "./catalogo";
import type { IdDoAvatar } from "./tipos";

interface Props {
  nome: string;
  fotoUrl?: string;
  avatar?: IdDoAvatar;
  /** em px */
  tamanho: number;
  className?: string;
  /** cor das iniciais quando não há foto nem avatar (o menu escuro usa outra) */
  classeDasIniciais?: string;
  /** sem rótulo próprio quando o nome já está escrito ao lado */
  decorativo?: boolean;
}

export function iniciais(nome: string) {
  return nome
    .split(" ")
    .filter(Boolean)
    .slice(0, 2)
    .map((parte) => parte[0] ?? "")
    .join("")
    .toUpperCase();
}

function Iniciais({ nome, classe }: { nome: string; classe?: string }) {
  return (
    <span
      className={cn(
        "grid size-full place-items-center bg-[#9dd5fa]/30 font-semibold text-[#001b7f] [[data-tema=escuro]_&]:text-[#9dd5fa]",
        classe,
      )}
    >
      {iniciais(nome)}
    </span>
  );
}

type Forma = "foto" | "avatar" | "iniciais";

// spec 097: foto, senão avatar escolhido, senão iniciais; foto que não carrega cai para o seguinte
export function AvatarDaPessoa(props: Props) {
  const { nome, fotoUrl, avatar, tamanho, className, decorativo } = props;
  const [fotoFalhou, setFotoFalhou] = useState<string | null>(null);
  const desenho = desenhoDoAvatar(avatar);
  const usaFoto = fotoUrl !== undefined && fotoUrl !== "" && fotoFalhou !== fotoUrl;
  const forma: Forma = usaFoto ? "foto" : desenho ? "avatar" : "iniciais";
  const estilo: CSSProperties = {
    width: tamanho,
    height: tamanho,
    fontSize: Math.max(9, tamanho * 0.38),
  };
  return (
    <span
      role={decorativo ? undefined : "img"}
      aria-label={decorativo ? undefined : nome}
      aria-hidden={decorativo || undefined}
      data-forma={forma}
      style={estilo}
      className={cn(
        "inline-grid shrink-0 place-items-center overflow-hidden rounded-full select-none",
        className,
      )}
    >
      {forma === "foto" && (
        <img
          src={fotoUrl}
          alt=""
          className="size-full object-cover"
          onError={() => setFotoFalhou(fotoUrl ?? null)}
        />
      )}
      {forma === "avatar" && desenho && <AvatarIlustrado desenho={desenho} tamanho={tamanho} />}
      {forma === "iniciais" && <Iniciais nome={nome} classe={props.classeDasIniciais} />}
    </span>
  );
}
