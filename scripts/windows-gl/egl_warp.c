/* libEGL.dll in front of ANGLE.
 *
 * GLFW asks this library for a display. The reply is an ANGLE Direct3D 11
 * display that uses Windows' software renderer (WARP). A machine with no
 * graphics driver, including a virtual machine, can still open the window.
 * The real ANGLE library sits beside this one as libEGL_angle.dll.
 */
#define WIN32_LEAN_AND_MEAN
#include <stdint.h>
#include <windows.h>

typedef int EGLint;
typedef unsigned int EGLenum;
typedef intptr_t EGLAttrib;
typedef void *EGLDisplay;
typedef void *EGLConfig;
typedef void *EGLContext;
typedef void *EGLSurface;

#define EGLAPIENTRY __stdcall

static HMODULE real_dll;

static int ensure(void) {
	wchar_t path[MAX_PATH];
	HMODULE self = NULL;
	wchar_t *slash;
	const wchar_t *name = L"libEGL_angle.dll";

	if (real_dll)
		return 1;
	if (!GetModuleHandleExW(GET_MODULE_HANDLE_EX_FLAG_FROM_ADDRESS | GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT,
			(LPCWSTR)ensure, &self))
		return 0;
	if (!GetModuleFileNameW(self, path, MAX_PATH))
		return 0;
	slash = wcsrchr(path, L'\\');
	if (!slash)
		return 0;
	if ((size_t)(slash - path) + 1 + wcslen(name) >= MAX_PATH)
		return 0;
	wcscpy(slash + 1, name);
	real_dll = LoadLibraryW(path);
	return real_dll != NULL;
}

static FARPROC sym(const char *name) {
	if (!ensure())
		return NULL;
	return GetProcAddress(real_dll, name);
}

__declspec(dllexport) void *EGLAPIENTRY eglGetDisplay(void *native) {
	typedef void *(EGLAPIENTRY *GetPlatform)(EGLenum, void *, const EGLAttrib *);
	GetPlatform get_platform = (GetPlatform)sym("eglGetPlatformDisplay");
	const EGLAttrib attribs[] = {
		0x3203, /* EGL_PLATFORM_ANGLE_TYPE_ANGLE */
		0x3208, /* EGL_PLATFORM_ANGLE_TYPE_D3D11_ANGLE */
		0x3209, /* EGL_PLATFORM_ANGLE_DEVICE_TYPE_ANGLE */
		0x320B, /* EGL_PLATFORM_ANGLE_DEVICE_TYPE_D3D_WARP_ANGLE */
		0x3038  /* EGL_NONE */
	};

	if (!get_platform)
		return NULL;
	return get_platform(0x3202 /* EGL_PLATFORM_ANGLE_ANGLE */, native, attribs);
}

#define FORWARD(ret, name, args, call)                                   \
	__declspec(dllexport) ret EGLAPIENTRY name args {                \
		typedef ret(EGLAPIENTRY *Fn) args;                       \
		Fn fn = (Fn)sym(#name);                                  \
		if (!fn)                                                 \
			return (ret)0;                                   \
		return fn call;                                          \
	}

FORWARD(int, eglGetConfigAttrib, (void *dpy, void *config, EGLint attr, EGLint *value), (dpy, config, attr, value))
FORWARD(int, eglGetConfigs, (void *dpy, void *configs, EGLint size, EGLint *count), (dpy, configs, size, count))
FORWARD(EGLint, eglGetError, (void), ())
FORWARD(int, eglInitialize, (void *dpy, EGLint *major, EGLint *minor), (dpy, major, minor))
FORWARD(int, eglTerminate, (void *dpy), (dpy))
FORWARD(int, eglBindAPI, (EGLenum api), (api))
FORWARD(void *, eglCreateContext, (void *dpy, void *config, void *share, const EGLint *attribs), (dpy, config, share, attribs))
FORWARD(int, eglDestroySurface, (void *dpy, void *surface), (dpy, surface))
FORWARD(int, eglDestroyContext, (void *dpy, void *context), (dpy, context))
FORWARD(void *, eglCreateWindowSurface, (void *dpy, void *config, void *win, const EGLint *attribs), (dpy, config, win, attribs))
FORWARD(int, eglMakeCurrent, (void *dpy, void *draw, void *read, void *context), (dpy, draw, read, context))
FORWARD(int, eglSwapBuffers, (void *dpy, void *surface), (dpy, surface))
FORWARD(int, eglSwapInterval, (void *dpy, EGLint interval), (dpy, interval))
FORWARD(const char *, eglQueryString, (void *dpy, EGLint name), (dpy, name))
FORWARD(void *, eglGetProcAddress, (const char *name), (name))
