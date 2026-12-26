import { useId } from "react";

import { Rosto } from "./partes";
import type { Desenho } from "./tipos";

interface Props {
  desenho: Desenho;
  tamanho: number;
  className?: string;
}

// desenho original em SVG, sem imagem externa: fundo suave, cabelo de trás, rosto, cabelo da frente e acessórios
export function AvatarIlustrado({ desenho, tamanho, className }: Props) {
  const recorte = useId();
  const cores = { pele: desenho.pele, cabelo: desenho.cabelo, roupa: desenho.roupa };
  return (
    <svg
      viewBox="0 0 64 64"
      width={tamanho}
      height={tamanho}
      aria-hidden
      focusable="false"
      className={className}
      data-avatar={desenho.id}
    >
      <clipPath id={recorte}>
        <circle cx={32} cy={32} r={32} />
      </clipPath>
      <g clipPath={`url(#${recorte})`}>
        <rect width={64} height={64} fill={desenho.fundo} />
        {desenho.atras?.(cores)}
        <Rosto {...cores} />
        {desenho.frente(cores)}
      </g>
    </svg>
  );
}
