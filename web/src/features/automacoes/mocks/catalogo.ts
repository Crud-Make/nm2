import type { Catalogo } from "../api/catalogo";
import catalogo from "./catalogo.json";

// só o modo mock e os testes. O JSON é o golden de MontarCatalogo(): o teste do Go (catalogo_golden_test.go) falha
// se ele divergir dos registros, e ATUALIZA_GOLDEN=1 regrava
export const catalogoDeExemplo = catalogo as Catalogo;
