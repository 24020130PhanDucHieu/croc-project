// Vite's ?raw query returns a file's text; the tests use it to inspect the CSS.
declare module "*.css?raw" {
  const text: string;
  export default text;
}
