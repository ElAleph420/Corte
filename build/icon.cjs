// Adapt the vector application mark for Windows at each native size.
const fs=require("fs"),{Resvg}=require("@resvg/resvg-js")
const svg=fs.readFileSync("ui/icon.svg")
for(let n of [16,24,32,48,64,128,256]){
 fs.writeFileSync('build/'+n+'.png',new Resvg(svg,{fitTo:{mode:'width',value:n}}).render().asPng())
}
