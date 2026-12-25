package main

/*
#cgo LDFLAGS: -framework Accelerate -framework CoreGraphics -framework ImageIO -lc++ -lz -lcurl -larchive
#include <stdlib.h>
#include <tesseract/capi.h>
#include <ImageIO/ImageIO.h>
#include <CoreGraphics/CoreGraphics.h>

// Render a single receipt at a bounded resolution, respecting camera orientation.
static int readPage(const char *path, int pdf, int index, unsigned char **buf, int *width,int *height) {
 CFURLRef url=CFURLCreateFromFileSystemRepresentation(NULL,(const UInt8*)path,strlen(path),false);
 CGPDFDocumentRef doc=NULL;
 CGPDFPageRef page=NULL;
 CGImageRef image=NULL;
 int w=0,h=0,n=0; double scale=1;
 if(pdf){
   doc=CGPDFDocumentCreateWithURL(url);
   if(doc && CGPDFDocumentIsUnlocked(doc)){
     n=CGPDFDocumentGetNumberOfPages(doc);
     if(n<=10) page=CGPDFDocumentGetPage(doc,index);
     if(page){
       CGRect b=CGPDFPageGetBoxRect(page,kCGPDFMediaBox);
       scale=fmin(300.0/72,4200/fmax(b.size.width,b.size.height));
       w=b.size.width*scale;h=b.size.height*scale;
       if(CGPDFPageGetRotationAngle(page)%180){int swap=w;w=h;h=swap;}
     }
   }
 }else{
   CGImageSourceRef src=CGImageSourceCreateWithURL(url,NULL);
   if(src){
     int max=3400;
     CFNumberRef size=CFNumberCreate(NULL,kCFNumberIntType,&max);
     const void *keys[]={kCGImageSourceCreateThumbnailFromImageAlways,kCGImageSourceCreateThumbnailWithTransform,kCGImageSourceThumbnailMaxPixelSize};
     const void *values[]={kCFBooleanTrue,kCFBooleanTrue,size};
     CFDictionaryRef opts=CFDictionaryCreate(NULL,keys,values,3,NULL,NULL);
     image=CGImageSourceCreateThumbnailAtIndex(src,0,opts);
     CFRelease(opts);CFRelease(size);CFRelease(src);
     if(image){w=CGImageGetWidth(image);h=CGImageGetHeight(image);n=1;}
   }
 }
 CFRelease(url);
 int ok=0;
 if(w>0 && h>0 && w<=4201 && h<=4201){
   CGColorSpaceRef gray=CGColorSpaceCreateDeviceGray();
   CGContextRef ctx=CGBitmapContextCreate(NULL,w,h,8,w,gray,kCGImageAlphaNone);
   CGColorSpaceRelease(gray);
   if(ctx){
     CGRect r=CGRectMake(0,0,w,h);
     CGContextSetGrayFillColor(ctx,1,1);CGContextFillRect(ctx,r);
     if(page){
       CGContextScaleCTM(ctx,scale,scale);
       CGContextConcatCTM(ctx,CGPDFPageGetDrawingTransform(page,kCGPDFMediaBox,CGRectMake(0,0,w/scale,h/scale),0,true));
       CGContextDrawPDFPage(ctx,page);
     }else CGContextDrawImage(ctx,r,image);
     *buf=malloc(w*h);
     if(*buf){
       memcpy(*buf,CGBitmapContextGetData(ctx),w*h);
       *width=w;*height=h;ok=1;
     }
     CGContextRelease(ctx);
   }
 }
 if(image) CGImageRelease(image);
 if(doc) CGPDFDocumentRelease(doc);
 return ok?n:(n>0 && n<=10 ? -n : 0);
}

*/
import "C"
import (
	"image"
	"path/filepath"
	"strings"
	"unsafe"
)

func renderPage(path string, index int) (*image.Gray, int) {
	p := C.CString(path)
	defer C.free(unsafe.Pointer(p))
	var pdf, w, h C.int
	var buf *C.uchar
	if filepath.Ext(path) == ".pdf" {
		pdf = 1
	}
	n := int(C.readPage(p, pdf, C.int(index), &buf, &w, &h))
	if buf == nil {
		return nil, -n
	}
	defer C.free(unsafe.Pointer(buf))
	return &image.Gray{Pix: C.GoBytes(unsafe.Pointer(buf), w*h), Stride: int(w), Rect: image.Rect(0, 0, int(w), int(h))}, n
}

func recognize(dir string, img *image.Gray) (string, int) {
	api := C.TessBaseAPICreate()
	defer C.TessBaseAPIDelete(api)
	data := C.CString(dir)
	langs := C.CString("ind+eng")
	defer C.free(unsafe.Pointer(data))
	defer C.free(unsafe.Pointer(langs))
	if C.TessBaseAPIInit3(api, data, langs) != 0 {
		return "", 0
	}
	C.TessBaseAPISetPageSegMode(api, C.PSM_SINGLE_BLOCK)
	C.TessBaseAPISetImage(api, (*C.uchar)(unsafe.Pointer(&img.Pix[0])), C.int(img.Rect.Dx()), C.int(img.Rect.Dy()), 1, C.int(img.Stride))
	C.TessBaseAPISetSourceResolution(api, 300)
	raw := C.TessBaseAPIGetUTF8Text(api)
	if raw == nil {
		return "", 0
	}
	defer C.TessDeleteText(raw)
	return strings.TrimSpace(C.GoString(raw)), int(C.TessBaseAPIMeanTextConf(api))
}
