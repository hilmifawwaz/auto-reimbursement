package main

/*
#cgo LDFLAGS: -framework Accelerate -framework Security -framework CoreGraphics -framework ImageIO -lc++ -lz -lcurl -larchive
#include <stdlib.h>
#include <tesseract/capi.h>
#include <Security/Security.h>
#include <ImageIO/ImageIO.h>
#include <CoreGraphics/CoreGraphics.h>

// Render a single receipt at a bounded resolution, respecting camera orientation.
static int readPage(TessBaseAPI *api, const char *path, int pdf, int index) {
 CFURLRef url=CFURLCreateFromFileSystemRepresentation(NULL,(const UInt8*)path,strlen(path),false);
 CGPDFDocumentRef doc=NULL;
 CGPDFPageRef page=NULL;
 CGImageRef image=NULL;
 int w=0,h=0,n=0;
 if(pdf){
   doc=CGPDFDocumentCreateWithURL(url);
   if(doc && CGPDFDocumentIsUnlocked(doc)){
     n=CGPDFDocumentGetNumberOfPages(doc);
     if(n<=10) page=CGPDFDocumentGetPage(doc,index);
     if(page){
       CGRect b=CGPDFPageGetBoxRect(page,kCGPDFMediaBox);
       double scale=fmin(3,3400/fmax(b.size.width,b.size.height));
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
 if(w>0 && h>0 && w<=3401 && h<=3401){
   CGColorSpaceRef gray=CGColorSpaceCreateDeviceGray();
   CGContextRef ctx=CGBitmapContextCreate(NULL,w,h,8,w,gray,kCGImageAlphaNone);
   CGColorSpaceRelease(gray);
   if(ctx){
     CGRect r=CGRectMake(0,0,w,h);
     CGContextSetGrayFillColor(ctx,1,1);CGContextFillRect(ctx,r);
     if(page){
       CGContextConcatCTM(ctx,CGPDFPageGetDrawingTransform(page,kCGPDFMediaBox,r,0,true));
       CGContextDrawPDFPage(ctx,page);
     }else CGContextDrawImage(ctx,r,image);
     TessBaseAPISetImage(api,CGBitmapContextGetData(ctx),w,h,1,w);
     ok=TessBaseAPIRecognize(api,NULL)==0;
     CGContextRelease(ctx);
   }
 }
 if(image) CGImageRelease(image);
 if(doc) CGPDFDocumentRelease(doc);
 return ok?n:0;
}

static int key(const char *account,const char *value,void **out,UInt32 *len){
 const char *service="id.notadinas.inference";
 SecKeychainItemRef item=NULL;
 OSStatus status=SecKeychainFindGenericPassword(NULL,strlen(service),service,strlen(account),account,len,out,&item);
 if(value){
   if(status==errSecItemNotFound) status=SecKeychainAddGenericPassword(NULL,strlen(service),service,strlen(account),account,strlen(value),value,NULL);
   else if(!status) status=SecKeychainItemModifyAttributesAndData(item,NULL,strlen(value),value);
 }
 if(item) CFRelease(item);
 return status;
}
*/
import "C"
import (
	"errors"
	"path/filepath"
	"strings"
	"unsafe"
)

func secret(account, value string, save bool) (string, error) {
	if dataFolder == "NotaDinasDev" {
		account = "dev:" + account
	}
	a := C.CString(account)
	defer C.free(unsafe.Pointer(a))
	var v *C.char
	if save {
		v = C.CString(value)
		defer C.free(unsafe.Pointer(v))
	}
	var out unsafe.Pointer
	var n C.UInt32
	status := C.key(a, v, &out, &n)
	if out != nil {
		defer C.SecKeychainItemFreeContent(nil, out)
	}
	if status != 0 {
		return "", errors.New("Keychain tidak dapat diakses. Masukkan kembali API key.")
	}
	return C.GoStringN((*C.char)(out), C.int(n)), nil
}
func recognize(dir, path string) (string, int) {
	api := C.TessBaseAPICreate()
	defer C.TessBaseAPIDelete(api)
	data := C.CString(dir)
	langs := C.CString("ind+eng")
	p := C.CString(path)
	defer C.free(unsafe.Pointer(data))
	defer C.free(unsafe.Pointer(langs))
	defer C.free(unsafe.Pointer(p))
	if C.TessBaseAPIInit3(api, data, langs) != 0 {
		return "", 0
	}
	pdf := C.int(0)
	if filepath.Ext(path) == ".pdf" {
		pdf = 1
	}
	var result []string
	score := 100
	for i := 1; ; i++ {
		n := int(C.readPage(api, p, pdf, C.int(i)))
		if n == 0 {
			return "", 0
		}
		raw := C.TessBaseAPIGetUTF8Text(api)
		if raw == nil {
			return "", 0
		}
		t := strings.TrimSpace(C.GoString(raw))
		C.TessDeleteText(raw)
		if t == "" {
			return "", 0
		}
		score = min(score, int(C.TessBaseAPIMeanTextConf(api)))
		result = append(result, t)
		if i >= n {
			break
		}
	}
	return strings.Join(result, "\n"), score
}
