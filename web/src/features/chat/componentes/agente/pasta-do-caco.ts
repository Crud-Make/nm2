import { createContext, useContext } from "react";

// a pasta da controladoria aberta na tela vai junto de cada envio ao Caco (spec 077, 4b)
export const PastaDoCaco = createContext<string | undefined>(undefined);
export const usePastaDoCaco = () => useContext(PastaDoCaco);
