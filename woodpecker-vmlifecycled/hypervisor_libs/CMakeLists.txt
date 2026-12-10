if (NOT WIN32 AND NOT LINUX)
    message(FATAL_ERROR "Unsupported build OS.")
endif()

if(WIN32)
    add_subdirectory("hyperv")
endif()

if(LINUX)
    add_subdirectory("qemu-kvm")
endif()