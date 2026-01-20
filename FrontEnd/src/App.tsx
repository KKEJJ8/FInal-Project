import axios from "axios"

import { Display } from "./components/Display"
import { Settings } from "./components/Settings"
import { ImageInput } from "./components/ImageInput"

import { useEffect, useState } from "react"


function App() {
  const [resolution, setResolution] = useState(40)  //resolution
  const [renderSize, setRenderSize] = useState(4)  // render size
  const [brightness, setBrightness] = useState(1)  // brightness
  const [imageFile, setImageFile] = useState<File | null>(null);  //imageFile
  const [imageLink, setImageLink] = useState("") //Imagelink

  const [displayData,setDisplayData] = useState<{Ascii: string; Color: {R: number; G: number; B: number;};}[]>()  //Converted Image

  const [isFile, setIsFile] = useState(false)//file or link to image

  const SERVER_URL = "http://localhost:3000/image"
  
  useEffect(() => {
    const delayDebounceFn = setTimeout(() => {
      handleApi();
    }, 1000)

    return () => clearTimeout(delayDebounceFn)
  }, [imageFile, imageLink, resolution, brightness]);

  function handleApi() {
    const formData = new FormData()  //create Form
    formData.append("image", (imageFile != null) ? imageFile : "null") //add Image file
    formData.append("link", imageLink) //add image link
    formData.append("resolution", resolution.toString()) //add resolution
    formData.append("brightness", brightness.toString()) //add brightness
    formData.append("isFile", isFile ? "true" : "false") //add isFile
    axios.post(SERVER_URL, formData).then((res) => {setDisplayData(res["data"]);}) //send to server
  }
  //Here bellow we can see my site visuals that were made with react, html,tailwind css
  //The display, Image Input, and settings tags are custom react components
  return (
    <div className="flex flex-col bg-black h-screen w-screen items-center justify-center overflow-hidden">
      <div className="flex flex-col w-[90%] h-[80%] justify-center items-center">
        <Display displayData={displayData} renderSize={renderSize}/>
        <ImageInput isFile={isFile} imageLink={imageLink} setIsFile={setIsFile} setImageLink={setImageLink} setImageFile={setImageFile}/>
        <Settings resolutionValue={resolution} renderSizeValue={renderSize} brightnessValue={brightness} onResolutionChange={(value : number) => {setResolution(value);}} onRenderSizeChange={(value : number) => {setRenderSize(value);}} onBrightnessChange={(value : number) => {setBrightness(value);}} />
      </div>
    </div>
  )
}

export default App
