find_package(protobuf CONFIG REQUIRED)

#vmlifecycle
add_library(woodpecker-vmlifecycle-proto STATIC
    woodpecker/common/api-request.proto
    woodpecker/vmlifecycle/request.proto
    woodpecker/vmlifecycle/response.proto
    woodpecker/vmlifecycle/methods/methods.proto
    woodpecker/vmlifecycle/methods/vm-op-request-params.proto
    woodpecker/vmlifecycle/data-structures/full-vm-metadata.proto
    woodpecker/vmlifecycle/data-structures/hardware-id-type-vendor-product.proto
    woodpecker/vmlifecycle/data-structures/hardware-status.proto
    woodpecker/vmlifecycle/data-structures/hardware-with-status.proto
    woodpecker/vmlifecycle/data-structures/hardware.proto
    woodpecker/vmlifecycle/data-structures/vm-disk-info.proto
    woodpecker/vmlifecycle/data-structures/vm-disk.proto
    woodpecker/vmlifecycle/data-structures/vm-metadata.proto
    woodpecker/vmlifecycle/hardware-list-response.proto
)

protobuf_generate(TARGET woodpecker-vmlifecycle-proto
    IMPORT_DIRS "${CMAKE_CURRENT_LIST_DIR}"
)
target_include_directories(woodpecker-vmlifecycle-proto PUBLIC ${CMAKE_CURRENT_BINARY_DIR})
target_link_libraries(woodpecker-vmlifecycle-proto PUBLIC protobuf::libprotobuf)


#Set up protobuf libraries.