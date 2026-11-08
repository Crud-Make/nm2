import { useState } from "react";

import { urlDaCapa, type FormularioPublico } from "../api/formulario";

interface Props {
  token: string;
  capa: FormularioPublico["capa"];
}

// imagem, título e subtítulo da capa; sem nada disso, nada aparece
export function Capa({ token, capa }: Props) {
  const [quebrou, setQuebrou] = useState(false);
  const imagem = capa?.temImagem === true && !quebrou;
  const titulo = capa?.titulo ?? "";
  const subtitulo = capa?.subtitulo ?? "";
  if (!imagem && titulo === "" && subtitulo === "") return null;
  return (
    <div className="flex flex-col gap-2">
      {imagem && (
        <img
          src={urlDaCapa(token)}
          alt=""
          className="max-h-56 w-full rounded-lg object-cover"
          onError={() => setQuebrou(true)}
        />
      )}
      {titulo !== "" && <p className="text-2xl font-semibold">{titulo}</p>}
      {subtitulo !== "" && <p className="text-base text-muted-foreground">{subtitulo}</p>}
    </div>
  );
}
